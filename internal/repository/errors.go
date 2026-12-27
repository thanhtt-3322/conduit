package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Lỗi của tầng repository, để handler không phải biết tới GORM.
var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("duplicated key")
)

// mapError đổi lỗi GORM sang lỗi của package và giữ lại ngữ cảnh.
func mapError(op string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return fmt.Errorf("repository: %s: %w", op, ErrDuplicate)
	default:
		return fmt.Errorf("repository: %s: %w", op, err)
	}
}
