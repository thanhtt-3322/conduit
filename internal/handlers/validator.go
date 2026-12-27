package handlers

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationError gom thông điệp theo tên field trong JSON.
type ValidationError struct {
	Fields map[string][]string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

// Validator nối go-playground/validator vào e.Validator.
type Validator struct {
	v *validator.Validate
}

// NewValidator dùng tag json làm tên field trong thông báo lỗi.
func NewValidator() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return name
	})
	return &Validator{v: v}
}

// Validate trả *ValidationError khi dữ liệu không đạt.
func (va *Validator) Validate(i any) error {
	err := va.v.Struct(i)
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		return err
	}
	fields := map[string][]string{}
	for _, fe := range errs {
		fields[fe.Field()] = append(fields[fe.Field()], message(fe))
	}
	return &ValidationError{Fields: fields}
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "can't be blank"
	default:
		return "is invalid"
	}
}
