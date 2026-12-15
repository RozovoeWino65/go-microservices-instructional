package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/reddit-clone/comment-service/internal/domain"
)

type CommentHandler struct {
	usecase domain.CommentUsecase
}

func NewCommentHandler(usecase domain.CommentUsecase) *CommentHandler {
	return &CommentHandler{usecase: usecase}
}

func (h *CommentHandler) RegisterRoutes(r chi.Router) {
	r.Post("/posts/{id}/comments", h.create)
	r.Get("/posts/{id}/comments", h.list)
	r.Delete("/comments/{id}", h.delete)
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
	case errors.Is(err, domain.ErrCommentNotFound), errors.Is(err, domain.ErrParentNotFound):
		status = http.StatusNotFound
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func (h *CommentHandler) create(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	postID := chi.URLParam(r, "id")
	var req domain.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	c, err := h.usecase.Create(r.Context(), postID, userID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *CommentHandler) list(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	comments, err := h.usecase.List(r.Context(), postID)
	if err != nil {
		writeError(w, err)
		return
	}
	if comments == nil {
		comments = []*domain.Comment{}
	}
	writeJSON(w, http.StatusOK, comments)
}

func (h *CommentHandler) delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	commentID := chi.URLParam(r, "id")
	if err := h.usecase.Delete(r.Context(), commentID, userID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *CommentHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "comment-service"})
}
