package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"github.com/reddit-clone/media-service/internal/domain"
)

type MediaHandler struct {
	usecase  domain.MediaUsecase
	maxBytes int64
}

func NewMediaHandler(usecase domain.MediaUsecase, maxUploadMB int64) *MediaHandler {
	return &MediaHandler{usecase: usecase, maxBytes: maxUploadMB * 1024 * 1024}
}

func (h *MediaHandler) RegisterRoutes(r chi.Router) {
	r.Post("/media/upload", h.upload)
	r.Get("/media/{filename}", h.serve)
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
	case errors.Is(err, domain.ErrMediaNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrUnsupportedType):
		status = http.StatusUnsupportedMediaType
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func (h *MediaHandler) upload(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxBytes+1024)
	if err := r.ParseMultipartForm(h.maxBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid multipart form or file too large"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "form field \"file\" is required"})
		return
	}
	defer file.Close()

	m, err := h.usecase.Upload(r.Context(), userID, domain.FileUpload{
		Filename: header.Filename,
		Reader:   file,
		Size:     header.Size,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *MediaHandler) serve(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	m, err := h.usecase.Get(r.Context(), filename)
	if err != nil {
		writeError(w, err)
		return
	}

	if _, statErr := os.Stat(m.Filepath); statErr != nil {
		writeJSON(w, http.StatusNotFound, errorBody{Error: "file missing from storage"})
		return
	}

	if m.MimeType != "" {
		w.Header().Set("Content-Type", m.MimeType)
	}
	w.Header().Set("Content-Disposition", "inline; filename=\""+filepath.Base(m.Filename)+"\"")
	http.ServeFile(w, r, m.Filepath)
}

func (h *MediaHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "media-service"})
}
