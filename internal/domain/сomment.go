package domain

import (
	"fmt"
	"time"
)

const (
	SortCreatedAtDesc = "created_at_desc"
	SortCreatedAtAsc  = "created_at_asc"
)

type Comment struct {
	ID        int64
	Path      string
	Author    string
	Content   string
	CreatedAt time.Time
	Depth     int
}

type GetRootsParams struct {
	Limit  int
	Offset int
	Sort   string
}

type SubtreeResult struct {
	Comments []Comment
	Total    int
}

func NewComment(author, content string) (*Comment, error) {
	if author == "" || len(author) > 100 {
		return nil, fmt.Errorf("%w: author must be 1–100 chars", ErrInvalidInput)
	}
	if content == "" || len(content) > 10000 {
		return nil, fmt.Errorf("%w: content must be 1–10000 chars", ErrInvalidInput)
	}
	return &Comment{Author: author, Content: content}, nil
}
