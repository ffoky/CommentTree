package domain

import "context"

type CommentRepository interface {
	Create(ctx context.Context, parentID *int64, author, content string) (*Comment, error)
	GetSubtree(ctx context.Context, rootID int64) ([]Comment, error)
	GetRoots(ctx context.Context, params GetRootsParams) (comments []Comment, total int, err error)
	Delete(ctx context.Context, id int64) error
	Search(ctx context.Context, query string, limit int) ([]Comment, error)
	Exists(ctx context.Context, id int64) (bool, error)
}
