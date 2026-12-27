package handlers

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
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
	// notblank: dùng cho *string. Với con trỏ, "required" chỉ kiểm tra khác nil
	// nên chuỗi rỗng vẫn lọt qua.
	_ = v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	})
	// maxbytes: "max" có sẵn đếm ký tự, còn bcrypt giới hạn theo byte.
	_ = v.RegisterValidation("maxbytes", func(fl validator.FieldLevel) bool {
		n, err := strconv.Atoi(fl.Param())
		return err == nil && len(fl.Field().String()) <= n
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
	case "required", "notblank":
		return "can't be blank"
	case "min":
		return "is too short (minimum is " + fe.Param() + " characters)"
	case "maxbytes":
		return "is too long (maximum is " + fe.Param() + " bytes)"
	default:
		return "is invalid"
	}
}
