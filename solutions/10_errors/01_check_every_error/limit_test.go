package checkerrors

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "limit")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadLimit(t *testing.T) {
	if n, err := ReadLimit(write(t, "100\n")); err != nil || n != 100 {
		t.Errorf("ReadLimit(\"100\\n\") = %d, %v; want 100, nil", n, err)
	}
	if n, err := ReadLimit(filepath.Join(t.TempDir(), "missing")); n != 0 || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadLimit on a missing file = %d, %v; want 0 and the error from os.ReadFile", n, err)
	}
	for content, want := range map[string]error{"unlimited": strconv.ErrSyntax, "99999999999999999999": strconv.ErrRange} {
		if n, err := ReadLimit(write(t, content)); n != 0 || !errors.Is(err, want) {
			t.Errorf("ReadLimit(%q) = %d, %v; want 0 and the error from strconv.Atoi", content, n, err)
		}
	}
}
