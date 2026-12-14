package domain

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrMediaNotFound   = errors.New("media not found")
	ErrUnsupportedType = errors.New("unsupported media type")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Media is the persisted metadata of an uploaded file.
type Media struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Filename  string    `json:"filename"`
	Filepath  string    `json:"filepath"`
	MimeType  string    `json:"mime_type"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// AllowedImageExtensions lists the image formats accepted for upload.
var AllowedImageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

// SanitizeFilename strips any path components and traversal sequences from a
// client-supplied filename, returning the bare base name.
func SanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)
	return name
}

type MediaRepository interface {
	Create(ctx context.Context, m *Media) error
	GetByFilename(ctx context.Context, filename string) (*Media, error)
}

type MediaUsecase interface {
	Upload(ctx context.Context, userID string, file FileUpload) (*Media, error)
	Get(ctx context.Context, filename string) (*Media, error)
}

// FileUpload is the abstraction of an incoming file provided by the delivery
// layer, so the usecase never touches multipart internals.
type FileUpload struct {
	Filename string
	Reader   io.Reader
	Size     int64
}
