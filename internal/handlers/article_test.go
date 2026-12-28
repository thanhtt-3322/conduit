package handlers_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArticleGet(t *testing.T) {
	tests := []struct {
		name     string
		slug     string
		want     int
		contains string
	}{
		{"bài tồn tại", "hello", http.StatusOK, `"slug":"hello"`},
		{"bài không tồn tại", "nope", http.StatusNotFound, `"not found"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newEnv(t).doRequest(get, "/api/articles/"+tt.slug, "", "")

			assert.Equal(t, tt.want, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.contains)
		})
	}
}

func TestArticleCreate(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		want     int
		contains string
		stored   int // số bài trong repository sau request
		cleared  int // số lần cache tag bị xóa
	}{
		{"hợp lệ", `{"article":{"title":"New Post","description":"d","body":"b","tagList":["wasm"]}}`,
			http.StatusCreated, `"tagList":["wasm"]`, 2, 1},
		{"thiếu title", `{"article":{"description":"d","body":"b"}}`,
			http.StatusUnprocessableEntity, `"title"`, 1, 0},
		{"JSON hỏng", `{"article":`,
			http.StatusBadRequest, `"errors"`, 1, 0},
		{"trùng title được thêm hậu tố slug", `{"article":{"title":"Hello","description":"d","body":"b"}}`,
			http.StatusCreated, `"slug":"hello-`, 2, 1},
		{"title trùng route feed", `{"article":{"title":"Feed","description":"d","body":"b"}}`,
			http.StatusCreated, `"slug":"feed-article"`, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := newEnv(t)

			rec := v.doRequest(post, "/api/articles", tt.body, tokenFor(t, jakeID))

			require.Equal(t, tt.want, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.contains)
			assert.Len(t, v.articles.articles, tt.stored)
			assert.Equal(t, tt.cleared, v.tags.invalidated)
		})
	}
}

func TestArticleOwnership(t *testing.T) {
	const change = `{"article":{"body":"new"}}`
	v := newEnv(t)
	v.run(t, []step{
		{name: "PUT không token", method: put, path: "/api/articles/hello", body: change, want: 401},
		{name: "PUT của người khác", method: put, path: "/api/articles/hello", body: change, as: janeID, want: 403},
		{name: "PUT bài không có", method: put, path: "/api/articles/nope", body: change, as: jakeID, want: 404},
		{name: "PUT field rỗng", method: put, path: "/api/articles/hello", body: `{"article":{"title":""}}`, as: jakeID, want: 422},
		{name: "PUT tagList", method: put, path: "/api/articles/hello", body: `{"article":{"tagList":["b","a"]}}`, as: jakeID, want: 200, contains: []string{`"tagList":["b","a"]`}},
		{name: "PUT tagList rỗng gỡ hết", method: put, path: "/api/articles/hello", body: `{"article":{"tagList":[]}}`, as: jakeID, want: 200, contains: []string{`"tagList":[]`}},
		{name: "PUT tagList null", method: put, path: "/api/articles/hello", body: `{"article":{"tagList":null}}`, as: jakeID, want: 422},
		{name: "PUT của tác giả", method: put, path: "/api/articles/hello", body: change, as: jakeID, want: 200, contains: []string{`"body":"new"`}},
		{name: "đổi title đổi slug", method: put, path: "/api/articles/hello", body: `{"article":{"title":"Bye Now","description":"x"}}`, as: jakeID, want: 200, contains: []string{`"slug":"bye-now"`}},
		{name: "DELETE của người khác", method: del, path: "/api/articles/bye-now", as: janeID, want: 403},
		{name: "DELETE của tác giả", method: del, path: "/api/articles/bye-now", as: jakeID, want: 204},
		{name: "GET sau khi xóa", method: get, path: "/api/articles/bye-now", want: 404},
	})
}

func TestArticleListsAndFavorite(t *testing.T) {
	v := newEnv(t)
	v.run(t, []step{
		{name: "danh sách", method: get, path: "/api/articles?limit=500&offset=-1", want: 200, contains: []string{`"articlesCount":1`}},
		{name: "limit không phải số", method: get, path: "/api/articles?limit=abc", want: 400},
		{name: "feed cần đăng nhập", method: get, path: "/api/articles/feed", want: 401},
		{name: "feed", method: get, path: "/api/articles/feed", as: janeID, want: 200, contains: []string{`"slug":"hello"`}},
		{name: "cursor rỗng là trang đầu", method: get, path: "/api/articles?cursor=", want: 200, contains: []string{`"nextCursor"`}},
		{name: "cursor sai", method: get, path: "/api/articles?cursor=%21%21", want: 422},
		{name: "favorite", method: post, path: "/api/articles/hello/favorite", as: janeID, want: 200, contains: []string{`"favorited":true`, `"favoritesCount":1`}},
		{name: "favorite lần nữa", method: post, path: "/api/articles/hello/favorite", as: janeID, want: 200, contains: []string{`"favoritesCount":1`}},
		{name: "khách không favorited", method: get, path: "/api/articles/hello", want: 200, contains: []string{`"favorited":false`, `"favoritesCount":1`}},
		{name: "unfavorite", method: del, path: "/api/articles/hello/favorite", as: janeID, want: 200, contains: []string{`"favoritesCount":0`}},
		{name: "favorite bài không có", method: post, path: "/api/articles/nope/favorite", as: janeID, want: 404},
	})
}

// Lỗi hạ tầng phải thành 500 chung chung, không lộ chi tiết.
func TestRepositoryFailureIs500(t *testing.T) {
	v := newEnv(t)
	v.articles.err = errBoom
	v.users.err = errBoom
	v.tags.err = errBoom
	for _, path := range []string{"/api/articles", "/api/articles/hello", "/api/articles/feed", "/api/user", "/api/tags", "/api/profiles/jake"} {
		t.Run(path, func(t *testing.T) {
			rec := v.doRequest(get, path, "", tokenFor(t, jakeID))

			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.NotContains(t, rec.Body.String(), "boom")
		})
	}
}
