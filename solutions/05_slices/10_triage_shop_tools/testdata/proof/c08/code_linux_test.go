package c08

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

func TestRunsOutOfFiles(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for i := range 200 {
		p := filepath.Join(dir, strconv.Itoa(i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	if got, err := TotalSize(paths[:10]); err != nil || got != 10 {
		t.Fatalf("ten files: %d, %v", got, err)
	}
	// 64 open files instead of 1,024, so 200 paths stand in for 50,000.
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &syscall.Rlimit{Cur: 64, Max: 64}); err != nil {
		t.Skip(err)
	}
	if _, err := TotalSize(paths); !errors.Is(err, syscall.EMFILE) {
		t.Errorf("got %v, want too many open files", err)
	}
}
