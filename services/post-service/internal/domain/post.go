package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrPostNotFound = errors.New("post not found")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Post is a text or link submission inside a subreddit.
type Post struct {
	ID          string    `json:"id"`
	SubredditID string    `json:"subreddit_id"`
	AuthorID    string    `json:"author_id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreatePostRequest is the payload for POST /posts.
type CreatePostRequest struct {
	SubredditID string `json:"subreddit_id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	URL         string `json:"url"`
}

type PostRepository interface {
	Create(ctx context.Context, p *Post) error
	GetByID(ctx context.Context, id string) (*Post, error)
	ListBySubreddit(ctx context.Context, subredditID string) ([]*Post, error)
}

type PostUsecase interface {
	Create(ctx context.Context, authorID string, req CreatePostRequest) (*Post, error)
	Get(ctx context.Context, id string) (*Post, error)
	ListBySubreddit(ctx context.Context, subredditID string) ([]*Post, error)
}
