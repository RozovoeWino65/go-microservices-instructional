package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/reddit-clone/notification-service/internal/domain"
)

type PostgresNotificationRepository struct {
	db *sql.DB
}

func NewPostgresNotificationRepository(db *sql.DB) *PostgresNotificationRepository {
	return &PostgresNotificationRepository{db: db}
}

// nullableUUID converts an optional UUID string into a SQL-friendly value so
// empty strings are stored as NULL instead of failing the uuid cast.
func nullableUUID(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func (r *PostgresNotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO notifications
		(id, user_id, actor_id, type, message, target_type, target_id, is_read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.ExecContext(ctx, q, n.ID, n.UserID, nullableUUID(n.ActorID), n.Type, n.Message, nullableText(n.TargetType), nullableUUID(n.TargetID), n.IsRead, n.CreatedAt)
	return err
}

func nullableText(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func (r *PostgresNotificationRepository) ListByUser(ctx context.Context, userID string) ([]*domain.Notification, error) {
	const q = `SELECT id, user_id, COALESCE(actor_id::text, ''), type, message,
		COALESCE(target_type, ''), COALESCE(target_id::text, ''), is_read, created_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.ActorID, &n.Type, &n.Message, &n.TargetType, &n.TargetID, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &n)
	}
	return out, rows.Err()
}
