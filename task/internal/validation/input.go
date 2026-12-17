package validation

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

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

func RequiredText(field, value string, maxLength int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || strings.ContainsRune(value, 0) || utf8.RuneCountInString(value) > maxLength {
		return "", fmt.Errorf("%w: %s must contain 1 to %d characters", ErrInvalidInput, field, maxLength)
	}
	return value, nil
}
