// Package gateway contains the api-gateway internals: JWT validation,
// reverse proxying and the development API log.
package gateway

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// APILogCapacity is the maximum number of records kept in memory. The buffer
// is a plain ring: the oldest entries are dropped first.
const APILogCapacity = 250

// APILogRecord is one metadata line for a request that passed through the
// gateway. It intentionally stores no request/response bodies, no query
// string, no Authorization header and no other secrets — only routing and
// timing metadata.
type APILogRecord struct {
	Time       time.Time `json:"time"`
	Method     string    `json:"method"`
	Path       string    `json:"path"` // URL path without the query string
	Status     int       `json:"status"`
	DurationMs float64   `json:"duration_ms"`
	RequestID  string    `json:"request_id,omitempty"`
}

// APILogResponse is the JSON envelope returned by GET /dev/api-logs.
// Records are newest-first.
type APILogResponse struct {
	Count   int            `json:"count"`
	Records []APILogRecord `json:"records"`
}

// APILogStore is a thread-safe, bounded, in-memory ring buffer of request
// metadata. It exists for local development only: the records are lost on
// every gateway restart.
type APILogStore struct {
	mu      sync.Mutex
	records []APILogRecord
}

// NewAPILogStore returns an empty store with capacity APILogCapacity.
func NewAPILogStore() *APILogStore {
	return &APILogStore{records: make([]APILogRecord, 0, APILogCapacity)}
}

// Add appends a record, dropping the oldest entry when the buffer is full.
func (s *APILogStore) Add(rec APILogRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.records) >= APILogCapacity {
		copy(s.records, s.records[1:])
		s.records[len(s.records)-1] = rec
		return
	}
	s.records = append(s.records, rec)
}

// Snapshot returns up to limit records, newest first. limit <= 0 means
// "everything".
func (s *APILogStore) Snapshot(limit int) []APILogRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	if limit <= 0 || limit > len(s.records) {
		limit = len(s.records)
	}

	out := make([]APILogRecord, limit)
	// Copy in reverse so the newest record lands at index 0.
	for i := 0; i < limit; i++ {
		out[i] = s.records[len(s.records)-1-i]
	}
	return out
}

// Clear removes every stored record.
func (s *APILogStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = s.records[:0]
}

// Len returns the number of stored records.
func (s *APILogStore) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.records)
}

// APILogMiddleware records metadata for every request routed through the
// gateway, including responses produced by the gateway itself (401/404/500).
// Requests to /dev/api-logs are excluded so the dashboard's own polling does
// not flood the log with its own entries.
func APILogMiddleware(store *APILogStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The dashboard polls these endpoints every ~2 seconds; logging
			// them would make the panel useless.
			if r.URL.Path == "/dev/api-logs" {
				next.ServeHTTP(w, r)
				return
			}

			rec := APILogRecord{
				Time:      time.Now(),
				Method:    r.Method,
				Path:      r.URL.Path,
				RequestID: chimiddleware.GetReqID(r.Context()),
			}

			rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()
			next.ServeHTTP(rw, r)
			rec.Status = rw.status
			rec.DurationMs = float64(time.Since(start).Nanoseconds()) / 1e6

			store.Add(rec)
		})
	}
}

// statusRecorder captures the status code written by downstream handlers.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Flush forwards to the underlying writer when it supports flushing so the
// reverse proxy can stream responses.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// HandleAPILogList serves GET /dev/api-logs: the most recent records,
// newest first.
func HandleAPILogList(store *APILogStore) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeAPILogJSON(w, http.StatusOK, APILogResponse{
			Count:   store.Len(),
			Records: store.Snapshot(APILogCapacity),
		})
	}
}

// HandleAPILogClear serves DELETE /dev/api-logs.
func HandleAPILogClear(store *APILogStore) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		store.Clear()
		writeAPILogJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
	}
}

func writeAPILogJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
