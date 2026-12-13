package checkerrors

import (
	"os"
	"path/filepath"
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
	if _, err := ReadLimit(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("ReadLimit on a missing file returned nil, want the error from os.ReadFile")
	}
	if _, err := ReadLimit(write(t, "unlimited")); err == nil {
		t.Error(`ReadLimit("unlimited") returned nil, want the error from strconv.Atoi`)
	}
}
