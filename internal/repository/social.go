package repository

import (
	"context"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// SocialRepository quản lý favorite và follow.
type SocialRepository struct {
	db *gorm.DB
}

// NewSocialRepository nhận *gorm.DB đã mở sẵn.
func NewSocialRepository(db *gorm.DB) *SocialRepository {
	return &SocialRepository{db: db}
}

// ArticleState là trạng thái của một bài viết đối với người đang xem.
type ArticleState struct {
	Favorited       bool
	FavoritesCount  int64
	FollowingAuthor bool
}

// Favorite thích một bài. Gọi lặp lại không lỗi, không thêm dòng, không tăng đếm.
func (r *SocialRepository) Favorite(ctx context.Context, userID, articleID uint) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Omit(clause.Associations).
			Create(&models.Favorite{UserID: userID, ArticleID: articleID})
		return addToCount(tx, articleID, res, 1)
	})
	return mapError("favorite", err)
}

// Unfavorite bỏ thích; xóa dòng không tồn tại không phải lỗi.
func (r *SocialRepository) Unfavorite(ctx context.Context, userID, articleID uint) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("user_id = ? AND article_id = ?", userID, articleID).
			Delete(&models.Favorite{})
		return addToCount(tx, articleID, res, -1)
	})
	return mapError("unfavorite", err)
}

// addToCount đổi bộ đếm chỉ khi res thực sự thêm hoặc xóa được dòng.
func addToCount(tx *gorm.DB, articleID uint, res *gorm.DB, delta int) error {
	if res.Error != nil || res.RowsAffected == 0 {
		return res.Error
	}
	// UpdateColumn: không đụng updated_at, vì thích bài không phải sửa bài.
	// DB tự cộng nên hai request đồng thời không ghi đè nhau.
	return tx.Model(&models.Article{}).Where("id = ?", articleID).
		UpdateColumn("favorites_count", gorm.Expr("favorites_count + ?", delta)).Error
}

// Follow theo dõi một người, lặp lại không lỗi.
func (r *SocialRepository) Follow(ctx context.Context, followerID, followingID uint) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.Follow{FollowerID: followerID, FollowingID: followingID}).Error
	return mapError("follow", err)
}

// Unfollow bỏ theo dõi.
func (r *SocialRepository) Unfollow(ctx context.Context, followerID, followingID uint) error {
	err := r.db.WithContext(ctx).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&models.Follow{}).Error
	return mapError("unfollow", err)
}

// Following cho biết viewer đang follow ai trong danh sách userIDs.
// viewerID = 0 (khách) thì không truy vấn gì.
func (r *SocialRepository) Following(ctx context.Context, viewerID uint, userIDs []uint) (map[uint]bool, error) {
	following := map[uint]bool{}
	if viewerID == 0 || len(userIDs) == 0 {
		return following, nil
	}
	var ids []uint
	err := r.db.WithContext(ctx).Model(&models.Follow{}).
		Where("follower_id = ? AND following_id IN ?", viewerID, userIDs).
		Pluck("following_id", &ids).Error
	for _, id := range ids {
		following[id] = true
	}
	return following, mapError("following", err)
}

// ArticleStates tính trạng thái cho cả trang bằng số truy vấn cố định,
// không phụ thuộc số bài.
func (r *SocialRepository) ArticleStates(ctx context.Context, viewerID uint, articles []models.Article) (map[uint]ArticleState, error) {
	states := make(map[uint]ArticleState, len(articles))
	if len(articles) == 0 {
		return states, nil
	}
	ids := make([]uint, 0, len(articles))
	authors := make([]uint, 0, len(articles))
	for _, a := range articles {
		ids = append(ids, a.ID)
		authors = append(authors, a.AuthorID)
	}

	var mine []uint
	if viewerID != 0 {
		err := r.db.WithContext(ctx).Model(&models.Favorite{}).
			Where("user_id = ? AND article_id IN ?", viewerID, ids).
			Pluck("article_id", &mine).Error
		if err != nil {
			return nil, mapError("favorited", err)
		}
	}
	following, err := r.Following(ctx, viewerID, authors)
	if err != nil {
		return nil, err
	}

	for _, a := range articles {
		states[a.ID] = ArticleState{
			Favorited:       slices.Contains(mine, a.ID),
			FavoritesCount:  a.FavoritesCount,
			FollowingAuthor: following[a.AuthorID],
		}
	}
	return states, nil
}
