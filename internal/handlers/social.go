package handlers

import (
	"context"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/middleware"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// SocialRepository là phần favorite/follow mà các handler cần.
type SocialRepository interface {
	Favorite(ctx context.Context, userID, articleID uint) error
	Unfavorite(ctx context.Context, userID, articleID uint) error
	Follow(ctx context.Context, followerID, followingID uint) error
	Unfollow(ctx context.Context, followerID, followingID uint) error
	Following(ctx context.Context, viewerID uint, userIDs []uint) (map[uint]bool, error)
	ArticleStates(ctx context.Context, viewerID uint, articles []models.Article) (map[uint]repository.ArticleState, error)
}

// presentArticles gắn favorited/following theo người đang xem rồi đổi sang DTO.
func presentArticles(c *echo.Context, social SocialRepository, articles []models.Article) ([]presenter.Article, error) {
	states, err := social.ArticleStates(c.Request().Context(), middleware.UserID(c), articles)
	if err != nil {
		return nil, err
	}
	out := make([]presenter.Article, 0, len(articles))
	for _, a := range articles {
		s := states[a.ID]
		out = append(out, presenter.NewArticle(a, presenter.Viewer{
			Favorited:       s.Favorited,
			FavoritesCount:  s.FavoritesCount,
			FollowingAuthor: s.FollowingAuthor,
		}))
	}
	return out, nil
}
