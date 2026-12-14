package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/media-service/internal/domain"
)

type PostgresMediaRepository struct {
	db *sql.DB
}

func NewPostgresMediaRepository(db *sql.DB) *PostgresMediaRepository {
	return &PostgresMediaRepository{db: db}
}

func (r *PostgresMediaRepository) Create(ctx context.Context, m *domain.Media) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO media (id, user_id, filename, filepath, mime_type, size, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, q, m.ID, m.UserID, m.Filename, m.Filepath, m.MimeType, m.Size, m.CreatedAt)
	return err
}

func (r *PostgresMediaRepository) GetByFilename(ctx context.Context, filename string) (*domain.Media, error) {
	const q = `SELECT id, user_id, filename, filepath, COALESCE(mime_type, ''), size, created_at FROM media WHERE filename = $1`
	var m domain.Media
	err := r.db.QueryRowContext(ctx, q, filename).Scan(&m.ID, &m.UserID, &m.Filename, &m.Filepath, &m.MimeType, &m.Size, &m.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMediaNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}
