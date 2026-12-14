package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/reddit-clone/post-service/internal/domain"
)

type PostHandler struct {
	usecase domain.PostUsecase
}

func NewPostHandler(usecase domain.PostUsecase) *PostHandler {
	return &PostHandler{usecase: usecase}
}

func (h *PostHandler) RegisterRoutes(r chi.Router) {
	r.Post("/posts", h.create)
	r.Get("/posts/{id}", h.get)
	r.Get("/subreddits/{id}/posts", h.listBySubreddit)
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
	case errors.Is(err, domain.ErrPostNotFound):
		status = http.StatusNotFound
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func (h *PostHandler) create(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	var req domain.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	p, err := h.usecase.Create(r.Context(), userID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *PostHandler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := h.usecase.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *PostHandler) listBySubreddit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	posts, err := h.usecase.ListBySubreddit(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if posts == nil {
		posts = []*domain.Post{}
	}
	writeJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "post-service"})
}
