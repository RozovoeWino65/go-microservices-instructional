package repository

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/vote-service/internal/domain"
)

type PostgresVoteRepository struct {
	db *sql.DB
}

func NewPostgresVoteRepository(db *sql.DB) *PostgresVoteRepository {
	return &PostgresVoteRepository{db: db}
}

func (r *PostgresVoteRepository) Upsert(ctx context.Context, v *domain.Vote) error {
	const q = `INSERT INTO votes (target_type, target_id, user_id, direction, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (target_type, target_id, user_id)
		DO UPDATE SET direction = EXCLUDED.direction, updated_at = EXCLUDED.updated_at`
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, q, v.TargetType, v.TargetID, v.UserID, v.Direction, now)
	return err
}

func (r *PostgresVoteRepository) Delete(ctx context.Context, targetType, targetID, userID string) error {
	const q = `DELETE FROM votes WHERE target_type = $1 AND target_id = $2 AND user_id = $3`
	_, err := r.db.ExecContext(ctx, q, targetType, targetID, userID)
	return err
}

func (r *PostgresVoteRepository) Score(ctx context.Context, targetType, targetID string) (*domain.Score, error) {
	const q = `SELECT
		COALESCE(SUM(CASE WHEN direction = 1 THEN 1 ELSE 0 END), 0) AS upvotes,
		COALESCE(SUM(CASE WHEN direction = -1 THEN 1 ELSE 0 END), 0) AS downvotes
		FROM votes WHERE target_type = $1 AND target_id = $2`
	s := &domain.Score{TargetType: targetType, TargetID: targetID}
	if err := r.db.QueryRowContext(ctx, q, targetType, targetID).Scan(&s.Upvotes, &s.Downvotes); err != nil {
		return nil, err
	}
	s.Score = s.Upvotes - s.Downvotes
	return s, nil
}
