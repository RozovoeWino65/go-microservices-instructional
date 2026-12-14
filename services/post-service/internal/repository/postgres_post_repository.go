package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/post-service/internal/domain"
)

type PostgresPostRepository struct {
	db *sql.DB
}

func NewPostgresPostRepository(db *sql.DB) *PostgresPostRepository {
	return &PostgresPostRepository{db: db}
}

func (r *PostgresPostRepository) Create(ctx context.Context, p *domain.Post) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO posts (id, subreddit_id, author_id, title, content, url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, q, p.ID, p.SubredditID, p.AuthorID, p.Title, p.Content, p.URL, p.CreatedAt)
	return err
}

const selectPost = `SELECT id, subreddit_id, author_id, title, content, url, created_at FROM posts`

func scanPost(scan func(dest ...interface{}) error) (*domain.Post, error) {
	var p domain.Post
	if err := scan(&p.ID, &p.SubredditID, &p.AuthorID, &p.Title, &p.Content, &p.URL, &p.CreatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostgresPostRepository) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	q := selectPost + ` WHERE id = $1`
	p, err := scanPost(r.db.QueryRowContext(ctx, q, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrPostNotFound
	}
	return p, err
}

func (r *PostgresPostRepository) ListBySubreddit(ctx context.Context, subredditID string) ([]*domain.Post, error) {
	q := selectPost + ` WHERE subreddit_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, subredditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Post
	for rows.Next() {
		p, err := scanPost(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
