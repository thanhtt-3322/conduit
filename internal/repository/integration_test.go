// Integration test: chạy với PostgreSQL thật trong container do
// testcontainers-go tạo. Cần Docker; không có Docker thì nhóm này bị SKIP.
package repository_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"

	"github.com/thanhtt-3322/conduit/internal/config"
	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

var (
	testDB     *gorm.DB
	skipReason string
)

// TestMain khởi động một PostgreSQL cho cả package rồi hủy khi xong.
func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()
	if err := dockerHealth(ctx); err != nil {
		skipReason = "integration test cần Docker: " + err.Error()
		return m.Run()
	}
	pg, err := postgres.Run(ctx, "postgres:16",
		postgres.WithDatabase("conduit_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	defer func() {
		if err := testcontainers.TerminateContainer(pg); err != nil {
			log.Printf("terminate container: %v", err)
		}
	}()
	if err != nil {
		log.Printf("start postgres: %v", err)
		return 1
	}
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Printf("connection string: %v", err)
		return 1
	}
	// Dùng đúng đường khởi tạo schema của server: migration + AutoMigrate.
	testDB, err = repository.Open(dsn, config.Pool{MaxOpenConns: 5, MaxIdleConns: 2}, false)
	if err == nil {
		err = repository.Migrate(testDB, dsn)
	}
	if err != nil {
		log.Printf("prepare database: %v", err)
		return 1
	}
	return m.Run()
}

func dockerHealth(ctx context.Context) (err error) {
	provider, err := testcontainers.ProviderDocker.GetProvider()
	if err != nil {
		return err
	}
	return provider.Health(ctx)
}

// newTx cô lập mỗi test trong một transaction luôn bị rollback. Transaction
// lồng bên trong repository trở thành SAVEPOINT nên vẫn chạy đúng.
func newTx(t *testing.T) *gorm.DB {
	t.Helper()
	if skipReason != "" {
		t.Skip(skipReason)
	}
	tx := testDB.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func newUser(t *testing.T, tx *gorm.DB, name string) *models.User {
	t.Helper()
	u := &models.User{Username: name, Email: name + "@example.com", Password: "hash"}
	require.NoError(t, repository.NewUserRepository(tx).Create(context.Background(), u))
	return u
}

func newArticle(t *testing.T, tx *gorm.DB, author *models.User, slug string, tags ...string) *models.Article {
	t.Helper()
	a := &models.Article{Slug: slug, Title: slug, Description: "d", Body: "b", AuthorID: author.ID}
	require.NoError(t, repository.NewArticleRepository(tx).CreateWithTags(context.Background(), a, tags))
	return a
}

func slugs(list []models.Article) []string {
	out := []string{}
	for _, a := range list {
		out = append(out, a.Slug)
	}
	return out
}

func count(t *testing.T, tx *gorm.DB, model any) int64 {
	t.Helper()
	var n int64
	require.NoError(t, tx.Model(model).Count(&n).Error)
	return n
}

func TestIntegrationCreateWithTags(t *testing.T) {
	tx := newTx(t)
	jake := newUser(t, tx, "jake")
	newArticle(t, tx, jake, "one", "go", "echo", "go", "")

	got, err := repository.NewArticleRepository(tx).FindBySlug(context.Background(), "one")
	require.NoError(t, err)
	assert.Equal(t, "jake", got.Author.Username)
	require.Len(t, got.Tags, 2, "tag lặp và tag rỗng bị bỏ")
	assert.Equal(t, "go", got.Tags[0].Name)
	assert.Equal(t, "echo", got.Tags[1].Name)

	newArticle(t, tx, jake, "two", "go")
	assert.EqualValues(t, 2, count(t, tx, &models.Tag{}), "tag đã có được dùng lại")
}

func TestIntegrationFilterByTagAndAuthor(t *testing.T) {
	tx := newTx(t)
	jake, jane := newUser(t, tx, "jake"), newUser(t, tx, "jane")
	newArticle(t, tx, jake, "jake-go", "go")
	newArticle(t, tx, jane, "jane-go", "go")
	newArticle(t, tx, jane, "jane-rust", "rust")
	repo := repository.NewArticleRepository(tx)

	for name, tc := range map[string]struct {
		filter repository.ArticleFilter
		want   []string
		total  int64
	}{
		"tag":            {repository.ArticleFilter{Tag: "go", Limit: 10}, []string{"jane-go", "jake-go"}, 2},
		"tag và author":  {repository.ArticleFilter{Tag: "go", Author: "jane", Limit: 10}, []string{"jane-go"}, 1},
		"tổng khi limit": {repository.ArticleFilter{Limit: 1}, []string{"jane-rust"}, 3},
		"không khớp":     {repository.ArticleFilter{Tag: "zig", Limit: 10}, []string{}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			got, total, err := repo.List(context.Background(), tc.filter)
			require.NoError(t, err)
			// Các bài trong cùng transaction trùng created_at nên thứ tự dựa vào id.
			assert.Equal(t, tc.want, slugs(got))
			assert.Equal(t, tc.total, total)
			for _, a := range got { // tag nạp bằng loadTags
				require.Len(t, a.Tags, 1, a.Slug)
				assert.Contains(t, a.Slug, a.Tags[0].Name)
			}
		})
	}
}

func TestIntegrationDuplicateSlugRollsBack(t *testing.T) {
	tx := newTx(t)
	jake := newUser(t, tx, "jake")
	newArticle(t, tx, jake, "same", "go")

	dup := &models.Article{Slug: "same", Title: "t", Description: "d", Body: "b", AuthorID: jake.ID}
	err := repository.NewArticleRepository(tx).CreateWithTags(context.Background(), dup, []string{"moi-1", "moi-2"})

	assert.ErrorIs(t, err, repository.ErrDuplicate)
	assert.EqualValues(t, 1, count(t, tx, &models.Article{}))
	assert.EqualValues(t, 1, count(t, tx, &models.Tag{}), "tag mới phải bị rollback")
}

func TestIntegrationFavoriteCounter(t *testing.T) {
	ctx := context.Background()
	tx := newTx(t)
	jake, jane := newUser(t, tx, "jake"), newUser(t, tx, "jane")
	a := newArticle(t, tx, jake, "liked")
	articles := repository.NewArticleRepository(tx)
	social := repository.NewSocialRepository(tx)

	stale, err := articles.FindBySlug(ctx, "liked") // đọc trước khi có lượt thích
	require.NoError(t, err)
	for range 3 {
		require.NoError(t, social.Favorite(ctx, jane.ID, a.ID))
	}
	stale.Body = "sửa"
	require.NoError(t, articles.Update(ctx, stale, nil))

	got, err := articles.FindBySlug(ctx, "liked")
	require.NoError(t, err)
	assert.EqualValues(t, 1, got.FavoritesCount, "Update không được ghi đè bộ đếm")

	states, err := social.ArticleStates(ctx, jane.ID, []models.Article{*got})
	require.NoError(t, err)
	assert.Equal(t, repository.ArticleState{Favorited: true, FavoritesCount: 1}, states[a.ID])

	for range 2 {
		require.NoError(t, social.Unfavorite(ctx, jane.ID, a.ID))
	}
	got, err = articles.FindBySlug(ctx, "liked")
	require.NoError(t, err)
	assert.Zero(t, got.FavoritesCount)
}

func TestIntegrationFeedAndCursor(t *testing.T) {
	ctx := context.Background()
	tx := newTx(t)
	jake, jane := newUser(t, tx, "jake"), newUser(t, tx, "jane")
	for _, s := range []string{"a", "b", "c"} {
		newArticle(t, tx, jane, s)
	}
	newArticle(t, tx, jake, "own")
	require.NoError(t, repository.NewSocialRepository(tx).Follow(ctx, jake.ID, jane.ID))
	repo := repository.NewArticleRepository(tx)

	feed, total, err := repo.Feed(ctx, jake.ID, 2, 0)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total)
	assert.Equal(t, []string{"c", "b"}, slugs(feed))

	// Duyệt từng trang 3 bài: không sót, không lặp dù created_at trùng nhau.
	var seen []string
	var cursor *repository.Cursor
	for {
		page, next, err := repo.ListAfter(ctx, repository.ArticleFilter{Limit: 3}, cursor)
		require.NoError(t, err)
		seen = append(seen, slugs(page)...)
		if next == nil {
			break
		}
		cursor = next
	}
	assert.Equal(t, []string{"own", "c", "b", "a"}, seen)
}

func TestIntegrationReplaceTags(t *testing.T) {
	ctx := context.Background()
	tx := newTx(t)
	jake := newUser(t, tx, "jake")
	newArticle(t, tx, jake, "old", "go", "echo")
	repo := repository.NewArticleRepository(tx)

	for _, want := range [][]string{{"echo", "moi", "go"}, {}} {
		a, err := repo.FindBySlug(ctx, "old")
		require.NoError(t, err)
		require.NoError(t, repo.Update(ctx, a, &want))

		got, err := repo.FindBySlug(ctx, "old")
		require.NoError(t, err)
		assert.Len(t, got.Tags, len(want))
		assert.ElementsMatch(t, want, got.TagOrder)
		if len(want) > 0 {
			assert.Equal(t, want, got.TagOrder, "giữ thứ tự client gửi")
		}
	}
}
