package router

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestMiddleware(t *testing.T) {
	e := New(Options{CORSOrigins: []string{"http://localhost:3000"}})
	e.GET("/api/panic", func(*echo.Context) error { panic("boom") })

	tests := []struct {
		path string
		want int
	}{
		{"/api/ping", http.StatusOK},
		{"/api/ping/", http.StatusOK}, // RemoveTrailingSlash
		{"/api/panic", http.StatusInternalServerError},
		{"/api/unknown", http.StatusNotFound},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != tt.want {
			t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.want)
		}
		if rec.Header().Get(echo.HeaderXRequestID) == "" {
			t.Errorf("GET %s: missing %s", tt.path, echo.HeaderXRequestID)
		}
	}
}

// Header giả không được giúp né giới hạn: mọi request vẫn tính cho một IP.
func TestLoginRateLimit(t *testing.T) {
	e := New(Options{LoginRatePerMinute: 2})
	var codes []int
	for i := range 3 {
		// Body rỗng bị 422 trước khi chạm DB, đủ để kiểm tra limiter.
		req := httptest.NewRequest(http.MethodPost, "/api/users/login", nil)
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i))
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}
	want := []int{http.StatusUnprocessableEntity, http.StatusUnprocessableEntity, http.StatusTooManyRequests}
	if !slices.Equal(codes, want) {
		t.Errorf("status = %v, want %v", codes, want)
	}
}
