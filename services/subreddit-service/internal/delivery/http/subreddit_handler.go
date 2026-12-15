package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/reddit-clone/subreddit-service/internal/domain"
)

type SubredditHandler struct {
	usecase domain.SubredditUsecase
}

func NewSubredditHandler(usecase domain.SubredditUsecase) *SubredditHandler {
	return &SubredditHandler{usecase: usecase}
}

func (h *SubredditHandler) RegisterRoutes(r chi.Router) {
	r.Post("/subreddits", h.create)
	r.Get("/subreddits", h.list)
	r.Get("/subreddits/{id}", h.get)
	r.Post("/subreddits/{id}/join", h.join)
	r.Delete("/subreddits/{id}/join", h.leave)
	r.Get("/health", h.health)
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

type errorBody struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrSubredditNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrNameTaken):
		status = http.StatusConflict
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func (h *SubredditHandler) create(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	var req domain.CreateSubredditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	s, err := h.usecase.Create(r.Context(), userID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func (h *SubredditHandler) list(w http.ResponseWriter, r *http.Request) {
	subs, err := h.usecase.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if subs == nil {
		subs = []*domain.Subreddit{}
	}
	writeJSON(w, http.StatusOK, subs)
}

func (h *SubredditHandler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s, err := h.usecase.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *SubredditHandler) join(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.usecase.Join(r.Context(), id, userID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "joined"})
}

func (h *SubredditHandler) leave(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.usecase.Leave(r.Context(), id, userID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}

func (h *SubredditHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "subreddit-service"})
}
