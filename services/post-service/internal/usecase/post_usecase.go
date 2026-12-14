package usecase

import (
	"context"
	"strings"

	"github.com/reddit-clone/post-service/internal/domain"
)

type PostUsecase struct {
	repo domain.PostRepository
}

func NewPostUsecase(repo domain.PostRepository) *PostUsecase {
	return &PostUsecase{repo: repo}
}

func (u *PostUsecase) Create(ctx context.Context, authorID string, req domain.CreatePostRequest) (*domain.Post, error) {
	if strings.TrimSpace(authorID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if strings.TrimSpace(req.SubredditID) == "" {
		return nil, &domain.ValidationError{Message: "subreddit_id is required"}
	}
	title := strings.TrimSpace(req.Title)
	if len(title) < 3 {
		return nil, &domain.ValidationError{Message: "title must be at least 3 characters"}
	}
	content := strings.TrimSpace(req.Content)
	link := strings.TrimSpace(req.URL)
	if content == "" && link == "" {
		return nil, &domain.ValidationError{Message: "either content or url is required"}
	}

	p := &domain.Post{
		SubredditID: req.SubredditID,
		AuthorID:    authorID,
		Title:       title,
		Content:     content,
		URL:         link,
	}
	if err := u.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *PostUsecase) Get(ctx context.Context, id string) (*domain.Post, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *PostUsecase) ListBySubreddit(ctx context.Context, subredditID string) ([]*domain.Post, error) {
	return u.repo.ListBySubreddit(ctx, subredditID)
}
