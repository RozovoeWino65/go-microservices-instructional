package usecase

import (
	"context"
	"strings"

	"github.com/reddit-clone/vote-service/internal/domain"
)

type VoteUsecase struct {
	repo domain.VoteRepository
}

func NewVoteUsecase(repo domain.VoteRepository) *VoteUsecase {
	return &VoteUsecase{repo: repo}
}

func (u *VoteUsecase) Cast(ctx context.Context, userID string, req domain.CastVoteRequest) (*domain.Vote, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if err := domain.ValidateTargetType(req.TargetType); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.TargetID) == "" {
		return nil, &domain.ValidationError{Message: "target_id is required"}
	}
	if err := domain.ValidateDirection(req.Direction); err != nil {
		return nil, err
	}

	v := &domain.Vote{
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
		UserID:     userID,
		Direction:  req.Direction,
	}

	if req.Direction == 0 {
		if err := u.repo.Delete(ctx, req.TargetType, req.TargetID, userID); err != nil {
			return nil, err
		}
		return v, nil
	}
	if err := u.repo.Upsert(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (u *VoteUsecase) GetScore(ctx context.Context, targetType, targetID string) (*domain.Score, error) {
	if err := domain.ValidateTargetType(targetType); err != nil {
		return nil, err
	}
	return u.repo.Score(ctx, targetType, targetID)
}
