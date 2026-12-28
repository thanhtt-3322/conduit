package handlers

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/thanhtt-3322/conduit/internal/presenter"
	"github.com/thanhtt-3322/conduit/internal/repository"
)

// encodeCursor gói (created_at, id) thành chuỗi mà client không cần hiểu.
func encodeCursor(c repository.Cursor) string {
	raw := fmt.Sprintf("%s|%d", c.CreatedAt.UTC().Format(time.RFC3339Nano), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeCursor trả nil cho chuỗi rỗng (trang đầu).
func decodeCursor(s string) (*repository.Cursor, error) {
	if s == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, errors.New("cursor: missing separator")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, err
	}
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, err
	}
	return &repository.Cursor{CreatedAt: createdAt, ID: uint(n)}, nil
}

// listByCursor trả {"articles":[...],"nextCursor":"..."|null}.
func (h *ArticleHandler) listByCursor(c *echo.Context, filter repository.ArticleFilter) error {
	after, err := decodeCursor(c.QueryParam("cursor"))
	if err != nil {
		return &presenter.APIError{Status: http.StatusUnprocessableEntity, Field: "cursor", Message: "is invalid"}
	}
	articles, next, err := h.repo.ListAfter(c.Request().Context(), filter, after)
	if err != nil {
		return err
	}
	out, err := presentArticles(c, h.social, articles)
	if err != nil {
		return err
	}
	var nextCursor *string
	if next != nil {
		s := encodeCursor(*next)
		nextCursor = &s
	}
	return c.JSON(http.StatusOK, map[string]any{
		"articles":   presenter.Summaries(out),
		"nextCursor": nextCursor,
	})
}
