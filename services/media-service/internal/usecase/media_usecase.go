package usecase

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/reddit-clone/media-service/internal/domain"
)

type MediaUsecase struct {
	repo        domain.MediaRepository
	storagePath string
	maxBytes    int64
}

func NewMediaUsecase(repo domain.MediaRepository, storagePath string, maxUploadMB int64) *MediaUsecase {
	return &MediaUsecase{repo: repo, storagePath: storagePath, maxBytes: maxUploadMB * 1024 * 1024}
}

// Upload validates, stores to disk and persists metadata for one file.
func (u *MediaUsecase) Upload(ctx context.Context, userID string, file domain.FileUpload) (*domain.Media, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	base := domain.SanitizeFilename(file.Filename)
	ext := strings.ToLower(filepath.Ext(base))
	if !domain.AllowedImageExtensions[ext] {
		return nil, domain.ErrUnsupportedType
	}
	if file.Size <= 0 {
		return nil, &domain.ValidationError{Message: "empty file"}
	}
	if file.Size > u.maxBytes {
		return nil, &domain.ValidationError{Message: fmt.Sprintf("file exceeds %d MB limit", u.maxBytes/1024/1024)}
	}

	storedName := fmt.Sprintf("%s_%s", uuid.NewString(), base)
	storedPath := filepath.Join(u.storagePath, storedName)

	if err := os.MkdirAll(u.storagePath, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Create(storedPath)
	if err != nil {
		return nil, err
	}
	written, err := io.Copy(f, file.Reader)
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(storedPath)
		return nil, err
	}
	if closeErr != nil {
		_ = os.Remove(storedPath)
		return nil, closeErr
	}

	m := &domain.Media{
		UserID:   userID,
		Filename: storedName,
		Filepath: storedPath,
		MimeType: extToMime(ext),
		Size:     written,
	}
	if err := u.repo.Create(ctx, m); err != nil {
		_ = os.Remove(storedPath)
		return nil, err
	}
	return m, nil
}

func (u *MediaUsecase) Get(ctx context.Context, filename string) (*domain.Media, error) {
	clean := domain.SanitizeFilename(filename)
	if clean != filename {
		return nil, domain.ErrMediaNotFound
	}
	return u.repo.GetByFilename(ctx, clean)
}

func extToMime(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}
