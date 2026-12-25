package c10

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
)

func TestSaysWhichFile(t *testing.T) {
	_, err := OpenPlan("plans/van7.txt")
	if !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "open plans/van7.txt: ") {
		t.Errorf("got %v", err)
	}
}
