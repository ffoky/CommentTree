package service

import (
	"context"
	"fmt"

	"CommentTree/internal/domain"
)

type commentService struct {
	repo domain.CommentRepository
}

func NewCommentService(repo domain.CommentRepository) domain.CommentService {
	return &commentService{repo: repo}
}

func (s *commentService) CreateComment(ctx context.Context, parentID *int64, author, content string) (*domain.Comment, error) {
	if _, err := domain.NewComment(author, content); err != nil {
		return nil, err
	}

	if parentID != nil {
		_, err := s.repo.GetSubtree(ctx, *parentID)
		if err != nil {
			return nil, err
		}
	}

	return s.repo.Create(ctx, parentID, author, content)
}

func (s *commentService) GetSubtree(ctx context.Context, rootID *int64, params domain.GetRootsParams) (*domain.SubtreeResult, error) {
	if rootID != nil {
		comments, err := s.repo.GetSubtree(ctx, *rootID)
		if err != nil {
			return nil, err
		}
		return &domain.SubtreeResult{Comments: comments}, nil
	}

	if params.Limit <= 0 {
		params.Limit = 50
	}
	if params.Sort == "" {
		params.Sort = domain.SortCreatedAtDesc
	}

	comments, total, err := s.repo.GetRoots(ctx, params)
	if err != nil {
		return nil, err
	}
	return &domain.SubtreeResult{Comments: comments, Total: total}, nil
}

func (s *commentService) DeleteComment(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *commentService) SearchComments(ctx context.Context, query string, limit int) ([]domain.Comment, error) {
	if query == "" {
		return nil, fmt.Errorf("%w: query is required", domain.ErrInvalidInput)
	}
	if limit <= 0 {
		limit = 50
	}
	return s.repo.Search(ctx, query, limit)
}
