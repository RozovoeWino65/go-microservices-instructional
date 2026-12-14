package usecase

import (
	"context"
	"strings"

	"github.com/reddit-clone/notification-service/internal/domain"
)

type NotificationUsecase struct {
	repo domain.NotificationRepository
}

func NewNotificationUsecase(repo domain.NotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{repo: repo}
}

func (u *NotificationUsecase) Create(ctx context.Context, req domain.CreateNotificationRequest) (*domain.Notification, error) {
	if strings.TrimSpace(req.UserID) == "" {
		return nil, &domain.ValidationError{Message: "user_id is required"}
	}
	if strings.TrimSpace(req.Type) == "" {
		return nil, &domain.ValidationError{Message: "type is required"}
	}
	if strings.TrimSpace(req.Message) == "" {
		return nil, &domain.ValidationError{Message: "message is required"}
	}

	n := &domain.Notification{
		UserID:     req.UserID,
		ActorID:    req.ActorID,
		Type:       req.Type,
		Message:    req.Message,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
	}
	if err := u.repo.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

func (u *NotificationUsecase) List(ctx context.Context, userID string) ([]*domain.Notification, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListByUser(ctx, userID)
}
