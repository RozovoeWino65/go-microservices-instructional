package domain

import (
	"context"
	"fmt"
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Vote is a single user's direction on a target. Direction is 1 (up), -1
// (down) or 0 (cancelled).
type Vote struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	UserID     string `json:"user_id"`
	Direction  int    `json:"direction"`
}

// CastVoteRequest is the payload for POST /votes.
type CastVoteRequest struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Direction  int    `json:"direction"`
}

// Score is the aggregated result returned by GET /votes/{type}/{id}.
type Score struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Upvotes    int    `json:"upvotes"`
	Downvotes  int    `json:"downvotes"`
	Score      int    `json:"score"`
}

// ValidateTargetType ensures the target type is one of the supported values.
func ValidateTargetType(t string) error {
	if t != "post" && t != "comment" {
		return &ValidationError{Message: fmt.Sprintf("invalid target_type %q, expected post or comment", t)}
	}
	return nil
}

// ValidateDirection ensures the direction is -1, 0 or 1.
func ValidateDirection(d int) error {
	if d < -1 || d > 1 {
		return &ValidationError{Message: "direction must be -1, 0 or 1"}
	}
	return nil
}

type VoteRepository interface {
	Upsert(ctx context.Context, v *Vote) error
	Delete(ctx context.Context, targetType, targetID, userID string) error
	Score(ctx context.Context, targetType, targetID string) (*Score, error)
}

type VoteUsecase interface {
	Cast(ctx context.Context, userID string, req CastVoteRequest) (*Vote, error)
	GetScore(ctx context.Context, targetType, targetID string) (*Score, error)
}
