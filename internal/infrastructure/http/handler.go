package http

import (
	"errors"
	"net/http"

	"CommentTree/internal/domain"
	"CommentTree/internal/infrastructure/http/generated"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service domain.CommentService
}

func NewHandler(service domain.CommentService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateComment(c *gin.Context) {
	var req generated.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
		return
	}

	comment, err := h.service.CreateComment(c.Request.Context(), req.ParentId, req.Author, req.Content)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toCommentResponse(comment))
}

func (h *Handler) GetSubtree(c *gin.Context, params generated.GetSubtreeParams) {
	rootsParams := domain.GetRootsParams{
		Limit:  derefIntOr(params.Limit, 50),
		Offset: derefIntOr(params.Offset, 0),
		Sort:   toSortOrder(params.Sort),
	}

	result, err := h.service.GetSubtree(c.Request.Context(), params.Parent, rootsParams)
	if err != nil {
		h.handleError(c, err)
		return
	}

	resp := generated.SubtreeResponse{
		Comments: toCommentResponses(result.Comments),
		Total:    result.Total,
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) DeleteComment(c *gin.Context, id int64) {
	if err := h.service.DeleteComment(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) SearchComments(c *gin.Context, params generated.SearchCommentsParams) {
	comments, err := h.service.SearchComments(c.Request.Context(), params.Q, derefIntOr(params.Limit, 50))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, generated.SearchResponse{
		Comments: toCommentResponses(comments),
	})
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, generated.ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, generated.ErrorResponse{Error: "internal server error"})
	}
}

func toCommentResponse(c *domain.Comment) generated.CommentResponse {
	return generated.CommentResponse{
		Id:        c.ID,
		Path:      c.Path,
		Author:    c.Author,
		Content:   c.Content,
		CreatedAt: c.CreatedAt,
		Depth:     c.Depth,
	}
}

func toCommentResponses(comments []domain.Comment) []generated.CommentResponse {
	result := make([]generated.CommentResponse, len(comments))
	for i := range comments {
		result[i] = toCommentResponse(&comments[i])
	}
	return result
}

func toSortOrder(s *generated.GetSubtreeParamsSort) string {
	if s == nil {
		return domain.SortCreatedAtDesc
	}
	return string(*s)
}

func derefIntOr(p *int, fallback int) int {
	if p == nil {
		return fallback
	}
	return *p
}
