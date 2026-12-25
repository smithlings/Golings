package c08

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "streets")
	for text, want := range map[string]int{"": 0, "Harbour Road\nMill Lane\n": 2} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := Closed(path); len(got) != want || err != nil {
			t.Errorf("%q gives %q, %v", text, got, err)
		}
	}
	if got, err := Closed(t.TempDir() + "/none"); got != nil || err != nil {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := Closed(t.TempDir()); err == nil {
		t.Error("a folder gives no error")
	}
}
