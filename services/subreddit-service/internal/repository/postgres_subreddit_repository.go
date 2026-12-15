package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/subreddit-service/internal/domain"
)

type PostgresSubredditRepository struct {
	db *sql.DB
}

func NewPostgresSubredditRepository(db *sql.DB) *PostgresSubredditRepository {
	return &PostgresSubredditRepository{db: db}
}

func (r *PostgresSubredditRepository) Create(ctx context.Context, s *domain.Subreddit) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO subreddits (id, name, description, creator_id, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, q, s.ID, s.Name, s.Description, s.CreatorID, s.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrNameTaken
		}
		return err
	}
	return nil
}

const selectSubreddit = `SELECT s.id, s.name, s.description, s.creator_id, s.created_at,
	(SELECT COUNT(*) FROM memberships m WHERE m.subreddit_id = s.id) AS member_count
	FROM subreddits s`

func scanSubreddit(scan func(dest ...interface{}) error) (*domain.Subreddit, error) {
	var s domain.Subreddit
	if err := scan(&s.ID, &s.Name, &s.Description, &s.CreatorID, &s.CreatedAt, &s.MemberCount); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *PostgresSubredditRepository) List(ctx context.Context) ([]*domain.Subreddit, error) {
	q := selectSubreddit + ` ORDER BY s.created_at DESC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Subreddit
	for rows.Next() {
		s, err := scanSubreddit(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *PostgresSubredditRepository) GetByID(ctx context.Context, id string) (*domain.Subreddit, error) {
	q := selectSubreddit + ` WHERE s.id = $1`
	s, err := scanSubreddit(r.db.QueryRowContext(ctx, q, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrSubredditNotFound
	}
	return s, err
}

func (r *PostgresSubredditRepository) AddMember(ctx context.Context, subredditID, userID string) error {
	const q = `INSERT INTO memberships (subreddit_id, user_id) VALUES ($1, $2)
		ON CONFLICT (subreddit_id, user_id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, q, subredditID, userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.ErrSubredditNotFound
		}
		return err
	}
	return nil
}

func (r *PostgresSubredditRepository) RemoveMember(ctx context.Context, subredditID, userID string) error {
	const q = `DELETE FROM memberships WHERE subreddit_id = $1 AND user_id = $2`
	_, err := r.db.ExecContext(ctx, q, subredditID, userID)
	return err
}
