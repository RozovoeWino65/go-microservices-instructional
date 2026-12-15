package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSubredditNotFound = errors.New("subreddit not found")
	ErrNameTaken         = errors.New("subreddit name already taken")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Subreddit is a community topic. MemberCount is computed on read.
type Subreddit struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatorID   string    `json:"creator_id"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateSubredditRequest is the payload for POST /subreddits.
type CreateSubredditRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SubredditRepository interface {
	Create(ctx context.Context, s *Subreddit) error
	List(ctx context.Context) ([]*Subreddit, error)
	GetByID(ctx context.Context, id string) (*Subreddit, error)
	AddMember(ctx context.Context, subredditID, userID string) error
	RemoveMember(ctx context.Context, subredditID, userID string) error
}

type SubredditUsecase interface {
	Create(ctx context.Context, creatorID string, req CreateSubredditRequest) (*Subreddit, error)
	List(ctx context.Context) ([]*Subreddit, error)
	Get(ctx context.Context, id string) (*Subreddit, error)
	Join(ctx context.Context, subredditID, userID string) error
	Leave(ctx context.Context, subredditID, userID string) error
}
