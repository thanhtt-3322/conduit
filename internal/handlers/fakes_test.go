// Bản giả trong RAM của các repository: test handler không cần database.
package handlers_test

import (
	"context"
	"errors"
	"slices"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// fakeArticleRepo thỏa handlers.ArticleRepository. err khác nil thì mọi lời
// gọi đều hỏng, để test nhánh 500.
type fakeArticleRepo struct {
	articles []*models.Article
	err      error
}

func (f *fakeArticleRepo) find(slug string) int {
	return slices.IndexFunc(f.articles, func(a *models.Article) bool { return a.Slug == slug })
}

func (f *fakeArticleRepo) all() []models.Article {
	out := []models.Article{}
	for _, a := range f.articles {
		out = append(out, *a)
	}
	return out
}

func (f *fakeArticleRepo) List(context.Context, repository.ArticleFilter) ([]models.Article, int64, error) {
	return f.all(), int64(len(f.articles)), f.err
}

func (f *fakeArticleRepo) Feed(context.Context, uint, int, int) ([]models.Article, int64, error) {
	return f.all(), int64(len(f.articles)), f.err
}

func (f *fakeArticleRepo) ListAfter(context.Context, repository.ArticleFilter, *repository.Cursor) ([]models.Article, *repository.Cursor, error) {
	return f.all(), nil, f.err
}

// FindBySlug trả bản sao, giống đọc từ database.
func (f *fakeArticleRepo) FindBySlug(_ context.Context, slug string) (*models.Article, error) {
	if f.err != nil {
		return nil, f.err
	}
	i := f.find(slug)
	if i < 0 {
		return nil, repository.ErrNotFound
	}
	a := *f.articles[i]
	return &a, nil
}

func (f *fakeArticleRepo) CreateWithTags(_ context.Context, a *models.Article, tags []string) error {
	if f.err != nil {
		return f.err
	}
	if f.find(a.Slug) >= 0 {
		return repository.ErrDuplicate
	}
	a.ID = uint(len(f.articles) + 1)
	for _, name := range tags {
		a.Tags = append(a.Tags, models.Tag{Name: name})
	}
	stored := *a
	f.articles = append(f.articles, &stored)
	return nil
}

func (f *fakeArticleRepo) Update(_ context.Context, a *models.Article, tags *[]string) error {
	if i := f.find(a.Slug); i >= 0 && f.articles[i].ID != a.ID {
		return repository.ErrDuplicate
	}
	if tags != nil {
		a.Tags, a.TagOrder = nil, *tags
		for _, name := range *tags {
			a.Tags = append(a.Tags, models.Tag{Name: name})
		}
	}
	for i, old := range f.articles {
		if old.ID == a.ID {
			stored := *a
			f.articles[i] = &stored
		}
	}
	return f.err
}

func (f *fakeArticleRepo) Delete(_ context.Context, a *models.Article) error {
	f.articles = slices.DeleteFunc(f.articles, func(x *models.Article) bool { return x.ID == a.ID })
	return f.err
}

// fakeUserRepo thỏa handlers.UserRepository, có kiểm tra trùng như unique index.
type fakeUserRepo struct {
	users []*models.User
	err   error
}

func (f *fakeUserRepo) by(match func(*models.User) bool) (*models.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	i := slices.IndexFunc(f.users, match)
	if i < 0 {
		return nil, repository.ErrNotFound
	}
	u := *f.users[i]
	return &u, nil
}

func (f *fakeUserRepo) FindByID(_ context.Context, id uint) (*models.User, error) {
	return f.by(func(u *models.User) bool { return u.ID == id })
}

func (f *fakeUserRepo) FindByUsername(_ context.Context, name string) (*models.User, error) {
	return f.by(func(u *models.User) bool { return u.Username == name })
}

func (f *fakeUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	return f.by(func(u *models.User) bool { return u.Email == email })
}

func (f *fakeUserRepo) taken(u *models.User) bool {
	return slices.ContainsFunc(f.users, func(x *models.User) bool {
		return x.ID != u.ID && (x.Email == u.Email || x.Username == u.Username)
	})
}

func (f *fakeUserRepo) Create(_ context.Context, u *models.User) error {
	if f.err != nil {
		return f.err
	}
	if f.taken(u) {
		return repository.ErrDuplicate
	}
	u.ID = uint(len(f.users) + 1)
	stored := *u
	f.users = append(f.users, &stored)
	return nil
}

func (f *fakeUserRepo) Update(_ context.Context, u *models.User) error {
	if f.taken(u) {
		return repository.ErrDuplicate
	}
	for i, old := range f.users {
		if old.ID == u.ID {
			stored := *u
			f.users[i] = &stored
		}
	}
	return f.err
}

type pair struct{ from, to uint }

// fakeSocialRepo thỏa handlers.SocialRepository.
type fakeSocialRepo struct {
	favorites map[pair]bool // user -> bài viết
	follows   map[pair]bool // người theo dõi -> tác giả
}

func (f *fakeSocialRepo) Favorite(_ context.Context, user, article uint) error {
	f.favorites[pair{user, article}] = true
	return nil
}

func (f *fakeSocialRepo) Unfavorite(_ context.Context, user, article uint) error {
	delete(f.favorites, pair{user, article})
	return nil
}

func (f *fakeSocialRepo) Follow(_ context.Context, follower, following uint) error {
	f.follows[pair{follower, following}] = true
	return nil
}

func (f *fakeSocialRepo) Unfollow(_ context.Context, follower, following uint) error {
	delete(f.follows, pair{follower, following})
	return nil
}

func (f *fakeSocialRepo) Following(_ context.Context, viewer uint, ids []uint) (map[uint]bool, error) {
	out := map[uint]bool{}
	for _, id := range ids {
		out[id] = f.follows[pair{viewer, id}]
	}
	return out, nil
}

func (f *fakeSocialRepo) ArticleStates(_ context.Context, viewer uint, list []models.Article) (map[uint]repository.ArticleState, error) {
	out := map[uint]repository.ArticleState{}
	for _, a := range list {
		var n int64
		for p := range f.favorites {
			if p.to == a.ID {
				n++
			}
		}
		out[a.ID] = repository.ArticleState{
			Favorited:       f.favorites[pair{viewer, a.ID}],
			FavoritesCount:  n,
			FollowingAuthor: f.follows[pair{viewer, a.AuthorID}],
		}
	}
	return out, nil
}

// fakeCommentRepo thỏa handlers.CommentRepository.
type fakeCommentRepo struct {
	comments []models.Comment
	nextID   uint
}

func (f *fakeCommentRepo) ListByArticle(_ context.Context, article uint) ([]models.Comment, error) {
	out := []models.Comment{}
	for _, c := range f.comments {
		if c.ArticleID == article {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeCommentRepo) Create(_ context.Context, c *models.Comment) error {
	f.nextID++
	c.ID = f.nextID
	f.comments = append(f.comments, *c)
	return nil
}

func (f *fakeCommentRepo) FindInArticle(_ context.Context, id, article uint) (*models.Comment, error) {
	for _, c := range f.comments {
		if c.ID == id && c.ArticleID == article {
			return &c, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeCommentRepo) Delete(_ context.Context, c *models.Comment) error {
	f.comments = slices.DeleteFunc(f.comments, func(x models.Comment) bool { return x.ID == c.ID })
	return nil
}

// fakeTags thỏa handlers.TagService.
type fakeTags struct {
	names       []string
	err         error
	invalidated int
}

func (f *fakeTags) List(context.Context) ([]string, error) { return f.names, f.err }
func (f *fakeTags) Invalidate(context.Context)             { f.invalidated++ }

var errBoom = errors.New("boom: chi tiết nội bộ")
