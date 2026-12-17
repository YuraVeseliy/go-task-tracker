package validation

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid input")

func ParseID(field, value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return "", fmt.Errorf("%w: %s must be a non-zero UUID", ErrInvalidInput, field)
	}
	return id.String(), nil
}
