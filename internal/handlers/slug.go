package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/gosimple/slug"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// slugFor sinh slug từ title. "feed" phải tránh vì /articles/feed là route
// khác; title không có chữ nào (vd "!!!") cũng cần một slug.
func slugFor(title string) string {
	switch s := slug.Make(title); s {
	case "":
		return "article"
	case "feed":
		return "feed-article"
	default:
		return s
	}
}

// saveWithUniqueSlug gọi save với slug mong muốn; đã có người dùng thì thêm
// hậu tố ngẫu nhiên rồi thử lại. Unique index là chốt chặn, nên hai request
// cùng title chạy song song vẫn đúng.
func saveWithUniqueSlug(a *models.Article, want string, save func() error) error {
	a.Slug = want
	for attempt := 0; ; attempt++ {
		err := save()
		if !errors.Is(err, repository.ErrDuplicate) || attempt == 3 {
			return err
		}
		suffix := make([]byte, 4)
		rand.Read(suffix) // không bao giờ trả lỗi
		a.Slug = want + "-" + hex.EncodeToString(suffix)
	}
}
