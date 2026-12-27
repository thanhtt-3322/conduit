// Package handlers nhận request, gọi repository và trả JSON.
package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// APIError là lỗi đã biết trước, được trả cho client dạng {"errors":{field:[message]}}.
type APIError struct {
	Status  int
	Field   string
	Message string
}

func (e *APIError) Error() string { return e.Field + " " + e.Message }

// StatusCode giúp echo.StatusCode và RequestLogger lấy đúng mã HTTP.
func (e *APIError) StatusCode() int { return e.Status }

func errNotFound() error {
	return &APIError{Status: http.StatusNotFound, Field: "body", Message: "not found"}
}

// errorResponse là format lỗi chung của RealWorld.
type errorResponse struct {
	Errors map[string][]string `json:"errors"`
}

// ErrorHandler là nơi DUY NHẤT ghi response lỗi.
func ErrorHandler(c *echo.Context, err error) {
	if r, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && r.Committed {
		return
	}

	var (
		status int
		fields map[string][]string
		ve     *ValidationError
		ae     *APIError
		he     *echo.HTTPError
	)
	switch {
	case errors.As(err, &ve):
		status, fields = http.StatusUnprocessableEntity, ve.Fields
	case errors.As(err, &ae):
		status, fields = ae.Status, map[string][]string{ae.Field: {ae.Message}}
	default:
		status = echo.StatusCode(err)
		msg := strings.ToLower(http.StatusText(status))
		if errors.As(err, &he) && he.Message != "" {
			msg = strings.ToLower(he.Message)
		}
		if status == 0 || status >= http.StatusInternalServerError {
			// Lỗi nội bộ (DB, panic...): chi tiết chỉ nằm trong log server.
			status, msg = http.StatusInternalServerError, "internal error"
			c.Logger().Error("unhandled error", "error", err)
		}
		fields = map[string][]string{"body": {msg}}
	}

	if wErr := c.JSON(status, errorResponse{Errors: fields}); wErr != nil {
		c.Logger().Error("write error response", "error", wErr)
	}
}
