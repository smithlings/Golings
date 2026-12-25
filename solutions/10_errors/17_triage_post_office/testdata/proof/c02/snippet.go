package c02

import (
	"errors"
	"fmt"
)

func ErrTooHeavy() error {
	return errors.New("too heavy for a letter")
}

func Check(grams int) error {
	if grams > 1000 {
		return fmt.Errorf("letter of %d g: %w", grams, ErrTooHeavy())
	}
	return nil
}
