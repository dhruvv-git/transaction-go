package account

import (
	"errors"
	"fmt"
)

// Domain errors exposed by account operations.
var (
	ErrNotFound      = errors.New("account not found")
	ErrAlreadyExists = errors.New("account already exists")
)

// NotFoundError wraps a missing account ID for richer messages.
type NotFoundError struct {
	ID int64
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("account %d not found", e.ID)
}

func (e NotFoundError) Is(target error) bool {
	return target == ErrNotFound
}
