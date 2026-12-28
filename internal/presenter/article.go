// Package presenter chuyển model thành JSON đúng format RealWorld.
// Model GORM không bao giờ được trả thẳng ra ngoài.
package presenter

import (
	"time"

	"github.com/thanhtt-3322/conduit/internal/models"
)

// ArticleSummary là bài viết trong danh sách: theo đặc tả không có body.
type ArticleSummary struct {
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	TagList        []string `json:"tagList"`
	CreatedAt      string   `json:"createdAt" example:"2026-12-28T03:22:56.637Z"`
	UpdatedAt      string   `json:"updatedAt" example:"2026-12-28T03:48:35.824Z"`
	Favorited      bool     `json:"favorited"`
	FavoritesCount int64    `json:"favoritesCount"`
	Author         Profile  `json:"author"`
}

// Article là một bài viết đầy đủ.
type Article struct {
	ArticleSummary
	Body string `json:"body"`
}

// Summaries bỏ body khỏi danh sách.
func Summaries(articles []Article) []ArticleSummary {
	out := make([]ArticleSummary, len(articles))
	for i, a := range articles {
		out[i] = a.ArticleSummary
	}
	return out
}

// Viewer là các field không nằm trong bảng articles, tính theo người đang xem.
type Viewer struct {
	Favorited       bool
	FavoritesCount  int64
	FollowingAuthor bool
}

// NewArticle đổi một model thành DTO. Author và Tags phải được nạp trước.
// Hàm thuần: không truy vấn DB để khỏi sinh N+1 ẩn.
func NewArticle(a models.Article, v Viewer) Article {
	tags := a.TagOrder
	if len(tags) == 0 { // bài tạo trước khi có TagOrder
		tags = make([]string, 0, len(a.Tags))
		for _, t := range a.Tags {
			tags = append(tags, t.Name)
		}
	}
	return Article{
		Body: a.Body,
		ArticleSummary: ArticleSummary{
			Slug:           a.Slug,
			Title:          a.Title,
			Description:    a.Description,
			TagList:        tags,
			CreatedAt:      formatTime(a.CreatedAt),
			UpdatedAt:      formatTime(a.UpdatedAt),
			Favorited:      v.Favorited,
			FavoritesCount: v.FavoritesCount,
			Author:         NewProfile(a.Author, v.FollowingAuthor),
		},
	}
}

// formatTime dùng đúng dạng của đặc tả: UTC, mili giây, hậu tố Z.
func formatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
