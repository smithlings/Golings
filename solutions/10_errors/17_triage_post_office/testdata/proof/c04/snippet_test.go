package c04

import (
	"errors"
	"testing"
)

func TestMadeUpWeight(t *testing.T) {
	if Weight(func() (int, error) { return 0, errors.New("no cable") }) != 1000 || Weight(func() (int, error) { return 250, nil }) != 250 {
		t.Error("not as the key says")
	}
}
