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

// NotFound là lỗi 404, key là tên tài nguyên: article, comment, profile.
func NotFound(resource string) *APIError {
	return &APIError{Status: http.StatusNotFound, Field: resource, Message: "not found"}
}

// Forbidden là lỗi 403 khi người gọi không phải chủ tài nguyên.
func Forbidden(resource string) *APIError {
	return &APIError{Status: http.StatusForbidden, Field: resource, Message: "forbidden"}
}
