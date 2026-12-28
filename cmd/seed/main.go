// Command seed sinh dữ liệu mẫu. Chạy lại nhiều lần không tạo bản ghi trùng.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
	"github.com/thanhtt-3322/conduit/internal/service"
)

// seedPassword là mật khẩu của các user mẫu, chỉ dùng trên máy phát triển.
const seedPassword = "password123"

var articleCount = flag.Int("articles", 50, "tổng số bài viết cần có (ít nhất 3)")

func main() {
	flag.Parse()
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := repository.Open(cfg.DatabaseURL, cfg.DB, cfg.DBLogSQL)
	if err != nil {
		return err
	}
	if err := repository.Migrate(db, cfg.DatabaseURL); err != nil {
		return err
	}

	return seed(db)
}

// seed dùng FirstOrCreate theo khóa tự nhiên nên chạy lại không nhân đôi.
func seed(db *gorm.DB) error {
	hash, err := service.HashPassword(seedPassword)
	if err != nil {
		return err
	}
	users := map[string]*models.User{}
	for _, name := range []string{"jake", "jane", "alex"} {
		u := &models.User{Username: name, Email: name + "@example.com", Password: hash}
		if err := db.Where(models.User{Username: name}).FirstOrCreate(u).Error; err != nil {
			return err
		}
		users[name] = u
	}

	tags := map[string]models.Tag{}
	for _, name := range []string{"go", "echo", "gorm", "docker", "testing"} {
		t := models.Tag{Name: name}
		if err := db.Where(t).FirstOrCreate(&t).Error; err != nil {
			return err
		}
		tags[name] = t
	}

	// Tạo theo thứ tự này nên "seed-3" là bài mới nhất.
	samples := []struct {
		slug, title, author string
		tags, comments      []string
	}{
		{"seed-1", "Seed 1", "jake", []string{"go", "echo"}, []string{"Hay quá", "Cảm ơn bạn"}},
		{"seed-2", "Seed 2", "jane", []string{"go", "gorm", "docker"}, []string{"Đã lưu lại"}},
		{"seed-3", "Seed 3", "jake", []string{"testing", "go"}, []string{"Chờ phần sau"}},
	}
	for _, s := range samples {
		a := models.Article{Slug: s.slug, Title: s.title, Description: "Bài mẫu " + s.title, Body: "Nội dung " + s.title, AuthorID: users[s.author].ID}
		res := db.Where(models.Article{Slug: s.slug}).FirstOrCreate(&a)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue // đã seed từ trước
		}
		list := make([]models.Tag, 0, len(s.tags))
		for _, name := range s.tags {
			list = append(list, tags[name])
		}
		if err := db.Model(&a).Omit("Tags.*").Association("Tags").Append(list); err != nil {
			return err
		}
		for _, body := range s.comments {
			other := users["jane"]
			if s.author == "jane" {
				other = users["jake"]
			}
			if err := db.Create(&models.Comment{Body: body, ArticleID: a.ID, AuthorID: other.ID}).Error; err != nil {
				return err
			}
		}
	}
	if err := seedBulk(db, users, tags); err != nil {
		return err
	}
	// jake follow jane để có dữ liệu cho feed.
	follow := models.Follow{FollowerID: users["jake"].ID, FollowingID: users["jane"].ID}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Omit(clause.Associations).Create(&follow).Error; err != nil {
		return err
	}
	slog.Info("seed done")
	return nil
}

// seedBulk thêm bài seed-4 … seed-N, chia đều cho 3 tác giả. Cứ bài thứ n lại
// gắn tag theo chu kỳ để mỗi bộ lọc trả một số lượng khác nhau.
func seedBulk(db *gorm.DB, users map[string]*models.User, tags map[string]models.Tag) error {
	authors := []string{"jake", "jane", "alex"}
	names := []string{"go", "echo", "gorm", "docker", "testing"}
	for i := 4; i <= *articleCount; i++ {
		title := fmt.Sprintf("Seed %d", i)
		a := models.Article{
			Slug: fmt.Sprintf("seed-%d", i), Title: title,
			Description: "Bài mẫu " + title, Body: "Nội dung " + title,
			AuthorID: users[authors[i%len(authors)]].ID,
		}
		res := db.Where(models.Article{Slug: a.Slug}).FirstOrCreate(&a)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue
		}
		tag := tags[names[i%len(names)]]
		if err := db.Model(&a).Omit("Tags.*").Association("Tags").Append(&tag); err != nil {
			return err
		}
	}
	return nil
}
