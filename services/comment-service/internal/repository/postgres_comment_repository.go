package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/comment-service/internal/domain"
)

type PostgresCommentRepository struct {
	db *sql.DB
}

func NewPostgresCommentRepository(db *sql.DB) *PostgresCommentRepository {
	return &PostgresCommentRepository{db: db}
}

func (r *PostgresCommentRepository) Create(ctx context.Context, c *domain.Comment) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	var parent interface{}
	if c.ParentID != "" {
		parent = c.ParentID
	}
	const q = `INSERT INTO comments (id, post_id, parent_id, author_id, content, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, q, c.ID, c.PostID, parent, c.AuthorID, c.Content, c.CreatedAt)
	return err
}

// parent_id is a nullable UUID column; cast to text before COALESCE so that the
// empty-string fallback does not require an impossible ''->uuid cast.
const selectComment = `SELECT id, post_id, COALESCE(parent_id::text, ''), author_id, content, created_at FROM comments`

func scanComment(scan func(dest ...interface{}) error) (*domain.Comment, error) {
	var c domain.Comment
	if err := scan(&c.ID, &c.PostID, &c.ParentID, &c.AuthorID, &c.Content, &c.CreatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PostgresCommentRepository) GetByID(ctx context.Context, id string) (*domain.Comment, error) {
	q := selectComment + ` WHERE id = $1`
	c, err := scanComment(r.db.QueryRowContext(ctx, q, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrCommentNotFound
	}
	return c, err
}

func (r *PostgresCommentRepository) Delete(ctx context.Context, commentID, userID string) error {
	const q = `DELETE FROM comments WHERE id = $1 AND author_id = $2`
	res, err := r.db.ExecContext(ctx, q, commentID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrCommentNotFound // Or ErrForbidden
	}
	return nil
}

func (r *PostgresCommentRepository) ListByPost(ctx context.Context, postID string) ([]*domain.Comment, error) {
	q := selectComment + ` WHERE post_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, q, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Comment
	for rows.Next() {
		c, err := scanComment(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
