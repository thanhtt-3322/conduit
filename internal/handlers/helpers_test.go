package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/thanhtt-3322/conduit/internal/models"
	"github.com/thanhtt-3322/conduit/internal/router"
	"github.com/thanhtt-3322/conduit/internal/service"
)

var testSecret = []byte("test-secret-test-secret-test-secret")

// bcrypt cố ý chậm nên chỉ băm một lần cho mọi test.
var passwordHash = sync.OnceValues(func() (string, error) {
	return service.HashPassword("password123")
})

const (
	jakeID = uint(1)
	janeID = uint(2)
)

// env là một app hoàn chỉnh (router, middleware, error handler thật) chạy
// trên repository giả.
type env struct {
	e        *echo.Echo
	articles *fakeArticleRepo
	users    *fakeUserRepo
	comments *fakeCommentRepo
	social   *fakeSocialRepo
	tags     *fakeTags
}

// newEnv tạo sẵn hai user và một bài viết "hello" của jake.
func newEnv(t *testing.T) *env {
	t.Helper()
	hash, err := passwordHash()
	require.NoError(t, err)
	jake := models.User{Username: "jake", Email: "jake@example.com", Password: hash}
	jake.ID = jakeID
	jane := models.User{Username: "jane", Email: "jane@example.com", Password: hash}
	jane.ID = janeID

	v := &env{
		articles: &fakeArticleRepo{articles: []*models.Article{{
			ID: 1, Slug: "hello", Title: "Hello", Description: "d", Body: "b",
			AuthorID: jakeID, Author: jake, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}}},
		users:    &fakeUserRepo{users: []*models.User{&jake, &jane}},
		comments: &fakeCommentRepo{},
		social:   &fakeSocialRepo{favorites: map[pair]bool{}, follows: map[pair]bool{}},
		tags:     &fakeTags{names: []string{"go", "echo"}},
	}
	v.e = router.New(router.Options{
		Articles: v.articles, Users: v.users, Comments: v.comments, Social: v.social, Tags: v.tags,
		JWTSecret: testSecret, Tokens: service.NewTokenIssuer(testSecret, time.Hour),
	})
	return v
}

// tokenFor sinh JWT hợp lệ cho một user.
func tokenFor(t *testing.T, userID uint) string {
	t.Helper()
	token, err := service.NewTokenIssuer(testSecret, time.Hour).Issue(userID)
	require.NoError(t, err)
	return token
}

// doRequest đi qua e.ServeHTTP như một request thật; token rỗng là khách.
func (v *env) doRequest(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Token "+token)
	}
	rec := httptest.NewRecorder()
	v.e.ServeHTTP(rec, req)
	return rec
}

// step là một request và kết quả mong đợi; contains là các đoạn phải có trong
// body trả về.
type step struct {
	name     string
	method   string
	path     string
	body     string
	as       uint // 0 là khách
	want     int
	contains []string
}

// run thực hiện các step theo thứ tự trên cùng một app.
func (v *env) run(t *testing.T, steps []step) {
	t.Helper()
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			token := ""
			if s.as != 0 {
				token = tokenFor(t, s.as)
			}
			rec := v.doRequest(s.method, s.path, s.body, token)
			require.Equal(t, s.want, rec.Code, "body: %s", rec.Body.String())
			for _, part := range s.contains {
				require.Contains(t, rec.Body.String(), part)
			}
		})
	}
}

const (
	get  = http.MethodGet
	post = http.MethodPost
	put  = http.MethodPut
	del  = http.MethodDelete
)
