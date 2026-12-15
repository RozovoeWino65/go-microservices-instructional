package gateway

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPILogStore_NewestFirst(t *testing.T) {
	store := NewAPILogStore()
	store.Add(APILogRecord{Method: "GET", Path: "/first", Status: 200})
	store.Add(APILogRecord{Method: "GET", Path: "/second", Status: 201})
	store.Add(APILogRecord{Method: "POST", Path: "/third", Status: 500})

	got := store.Snapshot(0)
	if len(got) != 3 {
		t.Fatalf("expected 3 records, got %d", len(got))
	}
	wantOrder := []string{"/third", "/second", "/first"}
	for i, want := range wantOrder {
		if got[i].Path != want {
			t.Errorf("record %d: got path %q, want %q", i, got[i].Path, want)
		}
	}
}

func TestAPILogStore_CapacityLimit(t *testing.T) {
	store := NewAPILogStore()

	// Push more entries than the buffer can hold.
	const total = APILogCapacity + 50
	for i := 0; i < total; i++ {
		store.Add(APILogRecord{Path: fmt.Sprintf("/req-%d", i)})
	}

	if got := store.Len(); got != APILogCapacity {
		t.Fatalf("expected buffer length %d, got %d", APILogCapacity, got)
	}

	snap := store.Snapshot(APILogCapacity)
	if len(snap) != APILogCapacity {
		t.Fatalf("snapshot size = %d, want %d", len(snap), APILogCapacity)
	}
	// Newest must be the last inserted record.
	if snap[0].Path != fmt.Sprintf("/req-%d", total-1) {
		t.Errorf("newest path = %q, want %q", snap[0].Path, fmt.Sprintf("/req-%d", total-1))
	}
	// The oldest surviving record must be exactly total-APILogCapacity.
	oldest := fmt.Sprintf("/req-%d", total-APILogCapacity)
	if snap[len(snap)-1].Path != oldest {
		t.Errorf("oldest surviving path = %q, want %q", snap[len(snap)-1].Path, oldest)
	}
}

func TestAPILogStore_SnapshotLimit(t *testing.T) {
	store := NewAPILogStore()
	for i := 0; i < 10; i++ {
		store.Add(APILogRecord{Path: fmt.Sprintf("/p-%d", i)})
	}
	got := store.Snapshot(3)
	if len(got) != 3 {
		t.Fatalf("expected 3 records, got %d", len(got))
	}
	if got[0].Path != "/p-9" || got[2].Path != "/p-7" {
		t.Errorf("unexpected snapshot order: %+v", got)
	}
}

func TestAPILogStore_Clear(t *testing.T) {
	store := NewAPILogStore()
	store.Add(APILogRecord{Path: "/a"})
	store.Add(APILogRecord{Path: "/b"})
	store.Clear()
	if store.Len() != 0 {
		t.Fatalf("expected empty store after clear, got %d", store.Len())
	}
	if snap := store.Snapshot(0); len(snap) != 0 {
		t.Fatalf("expected empty snapshot after clear, got %d", len(snap))
	}
}

func TestAPILogMiddleware_CapturesStatusAndMetadata(t *testing.T) {
	store := NewAPILogStore()

	handler := APILogMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodPost, "/subreddits?foo=bar", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	snap := store.Snapshot(0)
	if len(snap) != 1 {
		t.Fatalf("expected 1 record, got %d", len(snap))
	}
	got := snap[0]
	if got.Method != http.MethodPost {
		t.Errorf("method = %q, want POST", got.Method)
	}
	if got.Path != "/subreddits" {
		t.Errorf("path = %q, want /subreddits (query must be stripped)", got.Path)
	}
	if got.Status != http.StatusCreated {
		t.Errorf("status = %d, want 201", got.Status)
	}
	if got.DurationMs < 0 {
		t.Errorf("duration = %v, want >= 0", got.DurationMs)
	}
	if got.Time.IsZero() {
		t.Error("time must be set")
	}
}

func TestAPILogMiddleware_CapturesErrorStatus(t *testing.T) {
	store := NewAPILogStore()

	handler := APILogMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusUnauthorized, "missing or malformed Authorization header")
	}))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	snap := store.Snapshot(0)
	if len(snap) != 1 {
		t.Fatalf("expected 1 record, got %d", len(snap))
	}
	if snap[0].Status != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", snap[0].Status)
	}
}

func TestAPILogMiddleware_DefaultsTo200WhenNoWriteHeader(t *testing.T) {
	store := NewAPILogStore()

	handler := APILogMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	snap := store.Snapshot(0)
	if len(snap) != 1 || snap[0].Status != http.StatusOK {
		t.Fatalf("expected single 200 record, got %+v", snap)
	}
}

func TestAPILogMiddleware_ExcludesDevEndpoint(t *testing.T) {
	store := NewAPILogStore()

	handler := APILogMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/dev/api-logs", nil))
	}

	if store.Len() != 0 {
		t.Fatalf("dev/api-logs requests must not be logged, got %d records", store.Len())
	}
}

func TestAPILogListHandler_NewestFirst(t *testing.T) {
	store := NewAPILogStore()
	store.Add(APILogRecord{Method: "GET", Path: "/one", Status: 200})
	store.Add(APILogRecord{Method: "GET", Path: "/two", Status: 200})

	rec := httptest.NewRecorder()
	HandleAPILogList(store)(rec, httptest.NewRequest(http.MethodGet, "/dev/api-logs", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("content type = %q", ct)
	}
	body := rec.Body.String()
	if i, j := indexOf(body, "/two"), indexOf(body, "/one"); i < 0 || j < 0 || i > j {
		t.Errorf("expected /two before /one in body, got %s", body)
	}
}

func TestAPILogClearHandler(t *testing.T) {
	store := NewAPILogStore()
	store.Add(APILogRecord{Path: "/a"})

	rec := httptest.NewRecorder()
	HandleAPILogClear(store)(rec, httptest.NewRequest(http.MethodDelete, "/dev/api-logs", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if store.Len() != 0 {
		t.Fatalf("expected store cleared, got %d", store.Len())
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
