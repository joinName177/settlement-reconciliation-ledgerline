package validation

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrMissingID       = errors.New("missing identifier")
	ErrInvalidAmount   = errors.New("amount must be positive")
	ErrInvalidCurrency = errors.New("currency must be three letters")
)

func Required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s: %w", field, ErrMissingID)
	}
	return nil
}

func PositiveAmount(value int64, field string) error {
	if value <= 0 {
		return fmt.Errorf("%s: %w", field, ErrInvalidAmount)
	}
	return nil
}

func Currency(value string) error {
	value = strings.TrimSpace(value)
	if len(value) != 3 {
		return ErrInvalidCurrency
	}
	return nil
}

func OneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}
