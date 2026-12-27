package handlers

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
)

// CommentRepository là những gì CommentHandler cần.
type CommentRepository interface {
	ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error)
	Create(ctx context.Context, c *models.Comment) error
}

// CommentHandler phục vụ /api/articles/:slug/comments.
type CommentHandler struct {
	articles ArticleRepository
	comments CommentRepository
	users    UserFinder
}

// NewCommentHandler nhận dependency qua constructor.
func NewCommentHandler(a ArticleRepository, cm CommentRepository, u UserFinder) *CommentHandler {
	return &CommentHandler{articles: a, comments: cm, users: u}
}

type createCommentRequest struct {
	Comment struct {
		Body string `json:"body" validate:"required"`
	} `json:"comment"`
}

// List trả GET comments của một bài.
func (h *CommentHandler) List(c *echo.Context) error {
	a, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}
	comments, err := h.comments.ListByArticle(c.Request().Context(), a.ID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"comments": presenter.NewComments(comments)})
}

// Create trả POST comment.
func (h *CommentHandler) Create(c *echo.Context) error {
	user, err := currentUser(c, h.users)
	if err != nil {
		return err
	}
	var req createCommentRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	// Kiểm tra bài tồn tại TRƯỚC khi ghi để không sinh comment mồ côi.
	a, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}
	comment := &models.Comment{Body: req.Comment.Body, ArticleID: a.ID, AuthorID: user.ID}
	if err := h.comments.Create(c.Request().Context(), comment); err != nil {
		return err
	}
	comment.Author = *user
	return c.JSON(http.StatusCreated, map[string]any{"comment": presenter.NewComment(*comment)})
}
