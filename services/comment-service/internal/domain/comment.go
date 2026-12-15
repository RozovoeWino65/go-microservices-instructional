package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrParentNotFound  = errors.New("parent comment not found")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Comment is a discussion entry under a post. ParentID is empty for top-level
// comments and set for nested replies.
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	ParentID  string    `json:"parent_id,omitempty"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateCommentRequest is the payload for POST /posts/{id}/comments.
type CreateCommentRequest struct {
	Content  string `json:"content"`
	ParentID string `json:"parent_id"`
}

// NotificationRequest is the body sent to notification-service.
type NotificationRequest struct {
	UserID     string `json:"user_id"`
	ActorID    string `json:"actor_id"`
	Type       string `json:"type"`
	Message    string `json:"message"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type CommentRepository interface {
	Create(ctx context.Context, c *Comment) error
	ListByPost(ctx context.Context, postID string) ([]*Comment, error)
	GetByID(ctx context.Context, id string) (*Comment, error)
	Delete(ctx context.Context, commentID, userID string) error
}

// PostInfo is the minimal view of a post needed to route notifications.
type PostInfo struct {
	ID       string `json:"id"`
	AuthorID string `json:"author_id"`
}

// PostClient resolves post metadata from post-service.
type PostClient interface {
	GetPost(ctx context.Context, postID string) (*PostInfo, error)
}

// Notifier delivers a notification to notification-service.
type Notifier interface {
	Notify(ctx context.Context, req NotificationRequest) error
}

type CommentUsecase interface {
	Create(ctx context.Context, postID, authorID string, req CreateCommentRequest) (*Comment, error)
	List(ctx context.Context, postID string) ([]*Comment, error)
	Delete(ctx context.Context, commentID, userID string) error
}
