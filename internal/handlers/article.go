package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/middleware"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// ArticleRepository là những gì handler cần; khai báo ở phía dùng
// để test có thể thay bằng bản giả.
type ArticleRepository interface {
	List(ctx context.Context, f repository.ArticleFilter) ([]models.Article, int64, error)
	Feed(ctx context.Context, userID uint, limit, offset int) ([]models.Article, int64, error)
	ListAfter(ctx context.Context, f repository.ArticleFilter, after *repository.Cursor) ([]models.Article, *repository.Cursor, error)
	FindBySlug(ctx context.Context, slug string) (*models.Article, error)
	CreateWithTags(ctx context.Context, a *models.Article, tags []string) error
	// Update lưu bài viết; tags khác nil thì thay toàn bộ tag.
	Update(ctx context.Context, a *models.Article, tags *[]string) error
	Delete(ctx context.Context, a *models.Article) error
}

// ArticleHandler phục vụ /api/articles.
type ArticleHandler struct {
	repo   ArticleRepository
	users  UserFinder
	social SocialRepository
	tags   TagService
}

// NewArticleHandler nhận dependency qua constructor.
func NewArticleHandler(repo ArticleRepository, users UserFinder, social SocialRepository, tags TagService) *ArticleHandler {
	return &ArticleHandler{repo: repo, users: users, social: social, tags: tags}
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
		// Không gửi là giữ nguyên, [] là gỡ hết tag, null bị từ chối.
		TagList optionalStrings `json:"tagList" swaggertype:"array,string"`
	} `json:"article"`
}

// listQuery là các query param của danh sách và feed.
type listQuery struct {
	Tag       string `query:"tag"`
	Author    string `query:"author"`
	Favorited string `query:"favorited"`
	Limit     int    `query:"limit"`
	Offset    int    `query:"offset"`
}

const (
	defaultLimit = 20
	maxLimit     = 100 // chặn client kéo cả bảng
)

func (q *listQuery) normalize() {
	if q.Limit <= 0 {
		q.Limit = defaultLimit
	}
	q.Limit = min(q.Limit, maxLimit)
	q.Offset = max(q.Offset, 0)
}

func bindListQuery(c *echo.Context) (listQuery, error) {
	var q listQuery
	if err := echo.BindQueryParams(c, &q); err != nil {
		return q, err
	}
	q.normalize()
	return q, nil
}

// List godoc
//
//	@Summary	Danh sách bài viết
//	@Tags		articles
//	@Produce	json
//	@Param		tag query string false "Lọc theo tag"
//	@Param		author query string false "Username tác giả"
//	@Param		favorited query string false "Username người đã thích"
//	@Param		limit query int false "Mặc định 20, tối đa 100"
//	@Param		offset query int false "Mặc định 0"
//	@Success	200	{object}	presenter.ArticlesResponse
//	@Router		/articles [get]
func (h *ArticleHandler) List(c *echo.Context) error {
	logViewer(c)
	q, err := bindListQuery(c)
	if err != nil {
		return err
	}
	filter := repository.ArticleFilter{Tag: q.Tag, Author: q.Author, Favorited: q.Favorited, Limit: q.Limit, Offset: q.Offset}
	// Phần mở rộng ngoài đặc tả: có ?cursor (kể cả rỗng) là phân trang theo khóa.
	if c.QueryParams().Has("cursor") {
		return h.listByCursor(c, filter)
	}
	articles, total, err := h.repo.List(c.Request().Context(), filter)
	if err != nil {
		return err
	}
	return h.writeArticles(c, articles, total)
}

// Feed godoc
//
//	@Summary	Bài của người đang follow
//	@Tags		articles
//	@Produce	json
//	@Param		limit query int false "Mặc định 20, tối đa 100"
//	@Param		offset query int false "Mặc định 0"
//	@Security	Token
//	@Success	200	{object}	presenter.ArticlesResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Router		/articles/feed [get]
func (h *ArticleHandler) Feed(c *echo.Context) error {
	q, err := bindListQuery(c)
	if err != nil {
		return err
	}
	articles, total, err := h.repo.Feed(c.Request().Context(), middleware.UserID(c), q.Limit, q.Offset)
	if err != nil {
		return err
	}
	return h.writeArticles(c, articles, total)
}

func (h *ArticleHandler) writeArticles(c *echo.Context, articles []models.Article, total int64) error {
	out, err := presentArticles(c, h.social, articles)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.ArticlesResponse{Articles: presenter.Summaries(out), ArticlesCount: total})
}

func (h *ArticleHandler) writeArticle(c *echo.Context, status int, a *models.Article) error {
	out, err := presentArticles(c, h.social, []models.Article{*a})
	if err != nil {
		return err
	}
	return c.JSON(status, presenter.ArticleResponse{Article: out[0]})
}

// Favorite godoc
//
//	@Summary	Thích bài viết
//	@Tags		articles
//	@Produce	json
//	@Param		slug path string true "Slug bài viết"
//	@Security	Token
//	@Success	200	{object}	presenter.ArticleResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/articles/{slug}/favorite [post]
func (h *ArticleHandler) Favorite(c *echo.Context) error {
	return h.setFavorite(c, h.social.Favorite)
}

// Unfavorite godoc
//
//	@Summary	Bỏ thích
//	@Tags		articles
//	@Produce	json
//	@Param		slug path string true "Slug bài viết"
//	@Security	Token
//	@Success	200	{object}	presenter.ArticleResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/articles/{slug}/favorite [delete]
func (h *ArticleHandler) Unfavorite(c *echo.Context) error {
	return h.setFavorite(c, h.social.Unfavorite)
}

func (h *ArticleHandler) setFavorite(c *echo.Context, apply func(ctx context.Context, userID, articleID uint) error) error {
	a, err := h.find(c)
	if err != nil {
		return err
	}
	if err := apply(c.Request().Context(), middleware.UserID(c), a.ID); err != nil {
		return err
	}
	// Đọc lại để trả số lượt thích mới nhất.
	if a, err = h.find(c); err != nil {
		return err
	}
	return h.writeArticle(c, http.StatusOK, a)
}

// Get godoc
//
//	@Summary	Lấy bài theo slug
//	@Tags		articles
//	@Produce	json
//	@Param		slug path string true "Slug bài viết"
//	@Success	200	{object}	presenter.ArticleResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/articles/{slug} [get]
func (h *ArticleHandler) Get(c *echo.Context) error {
	logViewer(c)
	a, err := h.find(c)
	if err != nil {
		return err
	}
	return h.writeArticle(c, http.StatusOK, a)
}

// Create godoc
//
//	@Summary	Tạo bài viết
//	@Tags		articles
//	@Produce	json
//	@Param		request body createArticleRequest true "Body"
//	@Security	Token
//	@Success	201	{object}	presenter.ArticleResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	422	{object}	presenter.ErrorResponse
//	@Router		/articles [post]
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
		Title:       req.Article.Title,
		Description: req.Article.Description,
		Body:        req.Article.Body,
		AuthorID:    author.ID,
	}
	err = saveWithUniqueSlug(a, slugFor(a.Title), func() error {
		return h.repo.CreateWithTags(c.Request().Context(), a, req.Article.TagList)
	})
	if err != nil {
		return err
	}
	h.tags.Invalidate(c.Request().Context()) // có thể vừa thêm tag mới
	a.Author = *author
	return h.writeArticle(c, http.StatusCreated, a)
}

// Update godoc
//
//	@Summary	Sửa bài viết
//	@Tags		articles
//	@Produce	json
//	@Param		slug path string true "Slug bài viết"
//	@Param		request body updateArticleRequest true "Body"
//	@Security	Token
//	@Success	200	{object}	presenter.ArticleResponse
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	403	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Failure	422	{object}	presenter.ErrorResponse
//	@Router		/articles/{slug} [put]
func (h *ArticleHandler) Update(c *echo.Context) error {
	var req updateArticleRequest
	// BindBody: không cho query hay path ghi vào DTO.
	if err := echo.BindBody(c, &req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	a, err := middleware.Article(c)
	if err != nil {
		return err
	}
	in := req.Article
	if in.TagList.Set && in.TagList.Value == nil {
		return &presenter.APIError{Status: http.StatusUnprocessableEntity, Field: "tagList", Message: "can't be blank"}
	}
	newSlug := a.Slug
	if in.Title != nil {
		// Chỉ đổi slug khi phần chữ của title đổi, tránh làm hỏng link cũ.
		if slugFor(*in.Title) != slugFor(a.Title) {
			newSlug = slugFor(*in.Title)
		}
		a.Title = *in.Title
	}
	if in.Description != nil {
		a.Description = *in.Description
	}
	if in.Body != nil {
		a.Body = *in.Body
	}
	err = saveWithUniqueSlug(a, newSlug, func() error {
		return h.repo.Update(c.Request().Context(), a, in.TagList.Value)
	})
	if err != nil {
		return err
	}
	h.tags.Invalidate(c.Request().Context())
	return h.writeArticle(c, http.StatusOK, a)
}

// Delete godoc
//
//	@Summary	Xóa bài viết
//	@Tags		articles
//	@Produce	json
//	@Param		slug path string true "Slug bài viết"
//	@Security	Token
//	@Success	204	"Đã xóa"
//	@Failure	401	{object}	presenter.ErrorResponse
//	@Failure	403	{object}	presenter.ErrorResponse
//	@Failure	404	{object}	presenter.ErrorResponse
//	@Router		/articles/{slug} [delete]
func (h *ArticleHandler) Delete(c *echo.Context) error {
	a, err := middleware.Article(c)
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
		return nil, presenter.NotFound("article")
	}
	return a, err
}
