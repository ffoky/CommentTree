package domain

import "context"

type CommentService interface {
	CreateComment(ctx context.Context, parentID *int64, author, content string) (*Comment, error)
	GetSubtree(ctx context.Context, rootID *int64, params GetRootsParams) (*SubtreeResult, error)
	DeleteComment(ctx context.Context, id int64) error
	SearchComments(ctx context.Context, query string, limit int) ([]Comment, error)
}
