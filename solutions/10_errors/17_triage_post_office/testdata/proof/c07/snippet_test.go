package c07

import (
	"errors"
	"testing"
)

type full struct{}

func (full) Write([]byte) (int, error) { return 0, errors.New("disk full") }
func (full) Close() error              { return nil }

func TestLostError(t *testing.T) {
	if err := Report(full{}, []string{"214 parcels"}); err != nil {
		t.Errorf("got %v, so the error is not lost", err)
	}
}
