package c02

import (
	"errors"
	"testing"
)

func TestNeverTheSame(t *testing.T) {
	if err := Check(1001); err == nil || errors.Is(err, ErrTooHeavy()) {
		t.Errorf("errors.Is finds it in %v", err)
	}
}
