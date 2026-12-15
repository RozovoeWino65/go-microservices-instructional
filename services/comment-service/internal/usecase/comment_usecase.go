package usecase

import (
	"context"
	"log"
	"strings"

	"github.com/reddit-clone/comment-service/internal/domain"
)

type CommentUsecase struct {
	repo   domain.CommentRepository
	posts  domain.PostClient
	notify domain.Notifier
}

func NewCommentUsecase(repo domain.CommentRepository, posts domain.PostClient, notify domain.Notifier) *CommentUsecase {
	return &CommentUsecase{repo: repo, posts: posts, notify: notify}
}

func (u *CommentUsecase) Create(ctx context.Context, postID, authorID string, req domain.CreateCommentRequest) (*domain.Comment, error) {
	if strings.TrimSpace(authorID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if strings.TrimSpace(postID) == "" {
		return nil, &domain.ValidationError{Message: "post id is required"}
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, &domain.ValidationError{Message: "content is required"}
	}

	parentID := strings.TrimSpace(req.ParentID)
	if parentID != "" {
		parent, err := u.repo.GetByID(ctx, parentID)
		if err != nil {
			if err == domain.ErrCommentNotFound {
				return nil, &domain.ValidationError{Message: "parent comment does not exist"}
			}
			return nil, err
		}
		if parent.PostID != postID {
			return nil, &domain.ValidationError{Message: "parent comment belongs to a different post"}
		}
	}

	c := &domain.Comment{
		PostID:   postID,
		ParentID: parentID,
		AuthorID: authorID,
		Content:  content,
	}
	if err := u.repo.Create(ctx, c); err != nil {
		return nil, err
	}

	// Synchronously notify the post author (best-effort: do not fail the create).
	u.notifyPostAuthor(ctx, postID, authorID, c.ID)

	return c, nil
}

func (u *CommentUsecase) notifyPostAuthor(ctx context.Context, postID, actorID, commentID string) {
	post, err := u.posts.GetPost(ctx, postID)
	if err != nil {
		log.Printf("comment-service: could not resolve post %s author: %v", postID, err)
		return
	}
	if post.AuthorID == "" || post.AuthorID == actorID {
		// Do not notify yourself.
		return
	}
	err = u.notify.Notify(ctx, domain.NotificationRequest{
		UserID:     post.AuthorID,
		ActorID:    actorID,
		Type:       "comment",
		Message:    "Someone replied to your post",
		TargetType: "post",
		TargetID:   postID,
	})
	if err != nil {
		log.Printf("comment-service: failed to send notification for comment %s: %v", commentID, err)
	}
}

func (u *CommentUsecase) List(ctx context.Context, postID string) ([]*domain.Comment, error) {
	return u.repo.ListByPost(ctx, postID)
}

func (u *CommentUsecase) Delete(ctx context.Context, commentID, userID string) error {
	if strings.TrimSpace(userID) == "" {
		return &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.Delete(ctx, commentID, userID)
}
