package presenter

import "net/http"

// APIError là lỗi đã biết trước, trả cho client dạng {"errors":{field:[message]}}.
type APIError struct {
	Status  int
	Field   string
	Message string
}

func (e *APIError) Error() string { return e.Field + " " + e.Message }

// StatusCode giúp echo.StatusCode và RequestLogger lấy đúng mã HTTP.
func (e *APIError) StatusCode() int { return e.Status }

// ErrorResponse là format lỗi chung của RealWorld.
type ErrorResponse struct {
	Errors map[string][]string `json:"errors"`
}

// TokenError là lỗi 401 của phần xác thực.
func TokenError(message string) error {
	return &APIError{Status: http.StatusUnauthorized, Field: "token", Message: message}
}
