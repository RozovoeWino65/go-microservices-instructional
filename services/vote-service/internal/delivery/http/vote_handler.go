package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/reddit-clone/vote-service/internal/domain"
)

type VoteHandler struct {
	usecase domain.VoteUsecase
}

func NewVoteHandler(usecase domain.VoteUsecase) *VoteHandler {
	return &VoteHandler{usecase: usecase}
}

func (h *VoteHandler) RegisterRoutes(r chi.Router) {
	r.Post("/votes", h.cast)
	r.Get("/votes/{target_type}/{target_id}", h.score)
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
	if errors.As(err, &verr) {
		status = http.StatusBadRequest
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func (h *VoteHandler) cast(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}
	var req domain.CastVoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	v, err := h.usecase.Cast(r.Context(), userID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *VoteHandler) score(w http.ResponseWriter, r *http.Request) {
	targetType := chi.URLParam(r, "target_type")
	targetID := chi.URLParam(r, "target_id")
	s, err := h.usecase.GetScore(r.Context(), targetType, targetID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *VoteHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "vote-service"})
}
