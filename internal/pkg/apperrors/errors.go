package apperrors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
)

func NotFound(resource string) error {
	if resource == "" {
		return ErrNotFound
	}

	return fmt.Errorf("%w: %s", ErrNotFound, resource)
}

func Validation(message string) error {
	if message == "" {
		return ErrValidation
	}

	return fmt.Errorf("%w: %s", ErrValidation, message)
}
