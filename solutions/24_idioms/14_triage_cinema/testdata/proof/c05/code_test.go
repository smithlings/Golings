package c05

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestANewHallGetsAnError(t *testing.T) {
	data, err := OpenPlan(filepath.Join(t.TempDir(), "hall-3.txt"))
	if data != nil || err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %q, %v, want an error that lost its cause", data, err)
	}
}
