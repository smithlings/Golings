package templates

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFound(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "welcome.tmpl"), []byte("Hi {{.Name}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(dir, "welcome"); err != nil || got != "Hi {{.Name}}" {
		t.Errorf("Load = %q, %v; want the file contents, nil", got, err)
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := Load(t.TempDir(), "welcome")
	if err == nil {
		t.Fatal("Load of a missing template returned no error")
	}
	if !strings.HasPrefix(err.Error(), `load template "welcome": `) {
		t.Errorf("error = %q, want it to start with %q", err, `load template "welcome": `)
	}
	if !strings.Contains(err.Error(), "no such file") && !strings.Contains(err.Error(), "cannot find") {
		t.Errorf("error = %q, want the cause from os.ReadFile at the end", err)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("errors.Is(err, fs.ErrNotExist) = false, want true: the error kept the text of its cause but not the cause itself")
	}
}
