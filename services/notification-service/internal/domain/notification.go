package domain

import (
	"context"
	"time"
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Notification is an event delivered to a user.
type Notification struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	ActorID    string    `json:"actor_id,omitempty"`
	Type       string    `json:"type"`
	Message    string    `json:"message"`
	TargetType string    `json:"target_type,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateNotificationRequest is the body for POST /internal/notifications.
type CreateNotificationRequest struct {
	UserID     string `json:"user_id"`
	ActorID    string `json:"actor_id"`
	Type       string `json:"type"`
	Message    string `json:"message"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type NotificationRepository interface {
	Create(ctx context.Context, n *Notification) error
	ListByUser(ctx context.Context, userID string) ([]*Notification, error)
}

type NotificationUsecase interface {
	Create(ctx context.Context, req CreateNotificationRequest) (*Notification, error)
	List(ctx context.Context, userID string) ([]*Notification, error)
}
