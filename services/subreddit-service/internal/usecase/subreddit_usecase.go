package usecase

import (
	"context"
	"strings"

	"github.com/reddit-clone/subreddit-service/internal/domain"
)

type SubredditUsecase struct {
	repo domain.SubredditRepository
}

func NewSubredditUsecase(repo domain.SubredditRepository) *SubredditUsecase {
	return &SubredditUsecase{repo: repo}
}

func (u *SubredditUsecase) Create(ctx context.Context, creatorID string, req domain.CreateSubredditRequest) (*domain.Subreddit, error) {
	if strings.TrimSpace(creatorID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 3 {
		return nil, &domain.ValidationError{Message: "name must be at least 3 characters"}
	}
	name = strings.ToLower(strings.ReplaceAll(name, " ", "-"))

	s := &domain.Subreddit{
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		CreatorID:   creatorID,
	}
	if err := u.repo.Create(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (u *SubredditUsecase) List(ctx context.Context) ([]*domain.Subreddit, error) {
	return u.repo.List(ctx)
}

func (u *SubredditUsecase) Get(ctx context.Context, id string) (*domain.Subreddit, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *SubredditUsecase) Join(ctx context.Context, subredditID, userID string) error {
	if strings.TrimSpace(userID) == "" {
		return &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.AddMember(ctx, subredditID, userID)
}

func (u *SubredditUsecase) Leave(ctx context.Context, subredditID, userID string) error {
	if strings.TrimSpace(userID) == "" {
		return &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.RemoveMember(ctx, subredditID, userID)
}
