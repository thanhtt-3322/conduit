package handlers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Ba trường hợp của GET /api/user, dùng JWT do helper sinh ra.
func TestCurrentUserAuth(t *testing.T) {
	v := newEnv(t)
	tests := []struct {
		name  string
		token string
		want  int
	}{
		{"không token", "", 401},
		{"token sai", "abc.def.ghi", 401},
		{"token đúng", tokenFor(t, jakeID), 200},
		{"user của token đã bị xóa", tokenFor(t, 99), 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, v.doRequest(get, "/api/user", "", tt.token).Code)
		})
	}
}

func TestRegisterAndLogin(t *testing.T) {
	newEnv(t).run(t, []step{
		{name: "đăng ký", method: post, path: "/api/users", body: `{"user":{"username":"alex","email":"alex@example.com","password":"password123"}}`, want: 201, contains: []string{`"token":`}},
		{name: "trùng email", method: post, path: "/api/users", body: `{"user":{"username":"x","email":"jake@example.com","password":"password123"}}`, want: 409, contains: []string{`"email"`}},
		{name: "trùng username", method: post, path: "/api/users", body: `{"user":{"username":"jake","email":"x@example.com","password":"password123"}}`, want: 409, contains: []string{`"username"`}},
		{name: "mật khẩu ngắn", method: post, path: "/api/users", body: `{"user":{"username":"b","email":"b@example.com","password":"short"}}`, want: 422, contains: []string{`"password"`}},
		{name: "đăng nhập", method: post, path: "/api/users/login", body: `{"user":{"email":"jake@example.com","password":"password123"}}`, want: 200, contains: []string{`"username":"jake"`}},
		{name: "sai mật khẩu", method: post, path: "/api/users/login", body: `{"user":{"email":"jake@example.com","password":"wrong-pass"}}`, want: 401},
		{name: "email không có", method: post, path: "/api/users/login", body: `{"user":{"email":"no@example.com","password":"wrong-pass"}}`, want: 401},
		{name: "body hỏng", method: post, path: "/api/users/login", body: `{`, want: 400},
	})
}

func TestUpdateUser(t *testing.T) {
	newEnv(t).run(t, []step{
		{name: "đổi bio và mật khẩu", method: put, path: "/api/user", body: `{"user":{"bio":"hi","password":"new-password"}}`, as: jakeID, want: 200, contains: []string{`"bio":"hi"`}},
		{name: "xóa bio", method: put, path: "/api/user", body: `{"user":{"bio":""}}`, as: jakeID, want: 200, contains: []string{`"bio":null`}},
		{name: "đổi tên và email", method: put, path: "/api/user", body: `{"user":{"username":"jk","email":"jk@example.com","image":"http://x/y.png"}}`, as: jakeID, want: 200, contains: []string{`"username":"jk"`}},
		{name: "email đã dùng", method: put, path: "/api/user", body: `{"user":{"email":"jane@example.com"}}`, as: jakeID, want: 409},
		{name: "username rỗng", method: put, path: "/api/user", body: `{"user":{"username":""}}`, as: jakeID, want: 422},
		{name: "email null", method: put, path: "/api/user", body: `{"user":{"email":null}}`, as: jakeID, want: 422},
	})
}

func TestProfileAndFollow(t *testing.T) {
	newEnv(t).run(t, []step{
		{name: "khách xem profile", method: get, path: "/api/profiles/jake", want: 200, contains: []string{`"following":false`}},
		{name: "profile không có", method: get, path: "/api/profiles/nobody", want: 404},
		{name: "follow", method: post, path: "/api/profiles/jake/follow", as: janeID, want: 200, contains: []string{`"following":true`}},
		{name: "unfollow", method: del, path: "/api/profiles/jake/follow", as: janeID, want: 200, contains: []string{`"following":false`}},
		{name: "tự follow", method: post, path: "/api/profiles/jake/follow", as: jakeID, want: 422},
		{name: "follow người không có", method: post, path: "/api/profiles/nobody/follow", as: jakeID, want: 404},
		{name: "unfollow người không có", method: del, path: "/api/profiles/nobody/follow", as: jakeID, want: 404},
	})
}

func TestComments(t *testing.T) {
	newEnv(t).run(t, []step{
		{name: "tạo comment", method: post, path: "/api/articles/hello/comments", body: `{"comment":{"body":"hay"}}`, as: janeID, want: 201, contains: []string{`"body":"hay"`}},
		{name: "thiếu body", method: post, path: "/api/articles/hello/comments", body: `{"comment":{}}`, as: janeID, want: 422},
		{name: "bài không có", method: post, path: "/api/articles/nope/comments", body: `{"comment":{"body":"x"}}`, as: janeID, want: 404},
		{name: "danh sách", method: get, path: "/api/articles/hello/comments", want: 200, contains: []string{`"body":"hay"`}},
		{name: "danh sách của bài không có", method: get, path: "/api/articles/nope/comments", want: 404},
		{name: "xóa của người khác", method: del, path: "/api/articles/hello/comments/1", as: jakeID, want: 403},
		{name: "id không phải số", method: del, path: "/api/articles/hello/comments/abc", as: janeID, want: 404},
		{name: "comment không có", method: del, path: "/api/articles/hello/comments/9", as: janeID, want: 404},
		{name: "xóa của mình", method: del, path: "/api/articles/hello/comments/1", as: janeID, want: 204},
	})
}

func TestTags(t *testing.T) {
	newEnv(t).run(t, []step{
		{name: "danh sách tag", method: get, path: "/api/tags", want: 200, contains: []string{`{"tags":["go","echo"]}`}},
	})
}
