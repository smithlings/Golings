package c01

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCodes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codes")
	if err := os.WriteFile(path, []byte("20095\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Codes(path); got != "20095\n" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := Codes(path + "x"); err == nil {
		t.Error("no error for a file that is not there")
	}
}
