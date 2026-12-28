package repository

import (
	"time"

	"gorm.io/gorm"
)

// Mỗi scope đóng gói một điều kiện; giá trị rỗng nghĩa là không lọc.
type scope = func(*gorm.DB) *gorm.DB

// ByTag lọc bài có gắn tag.
func ByTag(tag string) scope {
	return func(db *gorm.DB) *gorm.DB {
		if tag == "" {
			return db
		}
		return db.
			Joins("JOIN article_tags atg ON atg.article_id = articles.id").
			Joins("JOIN tags t ON t.id = atg.tag_id").
			Where("t.name = ?", tag)
	}
}

// ByAuthor lọc bài theo username tác giả.
func ByAuthor(username string) scope {
	return func(db *gorm.DB) *gorm.DB {
		if username == "" {
			return db
		}
		return db.
			Joins("JOIN users u ON u.id = articles.author_id").
			Where("u.username = ?", username)
	}
}

// FavoritedBy lọc bài mà username đã thích.
func FavoritedBy(username string) scope {
	return func(db *gorm.DB) *gorm.DB {
		if username == "" {
			return db
		}
		return db.
			Joins("JOIN favorites fav ON fav.article_id = articles.id").
			Joins("JOIN users fu ON fu.id = fav.user_id").
			Where("fu.username = ?", username)
	}
}

// FollowedBy lọc bài của những người mà userID đang follow.
func FollowedBy(userID uint) scope {
	return func(db *gorm.DB) *gorm.DB {
		following := db.Session(&gorm.Session{NewDB: true}).
			Table("follows").Select("following_id").Where("follower_id = ?", userID)
		return db.Where("articles.author_id IN (?)", following)
	}
}

// Paginate áp LIMIT/OFFSET. Không dùng cho câu COUNT.
func Paginate(limit, offset int) scope {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit).Offset(offset)
	}
}

// Before lấy các bài đứng sau con trỏ theo thứ tự mới nhất trước.
// So sánh cặp (created_at, id) để index idx_articles_created_id dùng được.
func Before(createdAt time.Time, id uint) scope {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("(articles.created_at, articles.id) < (?, ?)", createdAt, id)
	}
}

func newestFirst(db *gorm.DB) *gorm.DB {
	return db.Order("articles.created_at DESC, articles.id DESC")
}
