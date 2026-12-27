package router

import (
	"net/http"
	"net/http/httptest"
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
