package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gosimple/slug"
	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// ArticleRepository là những gì handler cần; khai báo ở phía dùng
// để test có thể thay bằng bản giả.
type ArticleRepository interface {
	List(ctx context.Context) ([]models.Article, int64, error)
	FindBySlug(ctx context.Context, slug string) (*models.Article, error)
	CreateWithTags(ctx context.Context, a *models.Article, tags []string) error
	Update(ctx context.Context, a *models.Article) error
	Delete(ctx context.Context, a *models.Article) error
}

// ArticleHandler phục vụ /api/articles.
type ArticleHandler struct {
	repo  ArticleRepository
	users UserFinder
}

// NewArticleHandler nhận dependency qua constructor.
func NewArticleHandler(repo ArticleRepository, users UserFinder) *ArticleHandler {
	return &ArticleHandler{repo: repo, users: users}
}

// createArticleRequest là DTO riêng: chỉ chứa field client được phép gửi.
type createArticleRequest struct {
	Article struct {
		Title       string   `json:"title" validate:"required"`
		Description string   `json:"description" validate:"required"`
		Body        string   `json:"body" validate:"required"`
		TagList     []string `json:"tagList"`
	} `json:"article"`
}

// updateArticleRequest dùng con trỏ để phân biệt "không gửi" với "gửi rỗng".
// Cố ý không có id, slug, author: định danh chỉ lấy từ path.
type updateArticleRequest struct {
	Article struct {
		Title       *string `json:"title" validate:"omitnil,notblank"`
		Description *string `json:"description" validate:"omitnil,notblank"`
		Body        *string `json:"body" validate:"omitnil,notblank"`
	} `json:"article"`
}

// List trả GET /api/articles.
func (h *ArticleHandler) List(c *echo.Context) error {
	logViewer(c)
	articles, total, err := h.repo.List(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"articles":      presenter.NewArticles(articles),
		"articlesCount": total,
	})
}

// Get trả GET /api/articles/:slug.
func (h *ArticleHandler) Get(c *echo.Context) error {
	logViewer(c)
	a, err := h.find(c)
	if err != nil {
		return err
	}
	return writeArticle(c, http.StatusOK, a)
}

// Create trả POST /api/articles.
func (h *ArticleHandler) Create(c *echo.Context) error {
	author, err := currentUser(c, h.users)
	if err != nil {
		return err
	}
	var req createArticleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	a := &models.Article{
		Slug:        slug.Make(req.Article.Title),
		Title:       req.Article.Title,
		Description: req.Article.Description,
		Body:        req.Article.Body,
		AuthorID:    author.ID,
	}
	if err := h.repo.CreateWithTags(c.Request().Context(), a, req.Article.TagList); err != nil {
		return articleWriteError(err)
	}
	a.Author = *author
	return writeArticle(c, http.StatusCreated, a)
}

// Update trả PUT /api/articles/:slug, chỉ đổi field có gửi lên.
func (h *ArticleHandler) Update(c *echo.Context) error {
	var req updateArticleRequest
	// BindBody: không cho query hay path ghi vào DTO.
	if err := echo.BindBody(c, &req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	a, err := h.find(c)
	if err != nil {
		return err
	}
	in := req.Article
	if in.Title != nil && *in.Title != a.Title {
		a.Title = *in.Title
		a.Slug = slug.Make(*in.Title)
	}
	if in.Description != nil {
		a.Description = *in.Description
	}
	if in.Body != nil {
		a.Body = *in.Body
	}
	if err := h.repo.Update(c.Request().Context(), a); err != nil {
		return articleWriteError(err)
	}
	return writeArticle(c, http.StatusOK, a)
}

// Delete trả DELETE /api/articles/:slug.
func (h *ArticleHandler) Delete(c *echo.Context) error {
	a, err := h.find(c)
	if err != nil {
		return err
	}
	if err := h.repo.Delete(c.Request().Context(), a); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ArticleHandler) find(c *echo.Context) (*models.Article, error) {
	return findArticle(c, h.repo)
}

// findArticle đọc bài theo :slug và đổi ErrNotFound thành 404.
func findArticle(c *echo.Context, repo ArticleRepository) (*models.Article, error) {
	a, err := repo.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errNotFound()
	}
	return a, err
}

func articleWriteError(err error) error {
	if errors.Is(err, repository.ErrDuplicate) {
		return &presenter.APIError{Status: http.StatusConflict, Field: "title", Message: "has already been taken"}
	}
	return err
}

func writeArticle(c *echo.Context, status int, a *models.Article) error {
	return c.JSON(status, map[string]any{"article": presenter.NewArticle(*a)})
}
