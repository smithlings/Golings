package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMissingFileUsesDefault(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || got != Default {
		t.Errorf("Load(missing) = %+v, %v; want Default, nil", got, err)
	}
}

func TestPartialFileKeepsDefaults(t *testing.T) {
	got, err := Load(write(t, `{"workers": 8}`))
	want := Config{Addr: ":8080", Workers: 8}
	if err != nil || got != want {
		t.Errorf("Load = %+v, %v; want %+v, nil", got, err, want)
	}
}

func TestBadJSON(t *testing.T) {
	path := write(t, `{"workers": `)
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load(bad JSON) returned no error")
	}
	if !strings.HasPrefix(err.Error(), "load config "+path+": ") {
		t.Errorf("error = %q, want it to start with %q", err, "load config "+path+": ")
	}
	if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
		t.Errorf("error = %v, want it to wrap the *json.SyntaxError", err)
	}
}

func TestInvalidValuesAllReported(t *testing.T) {
	_, err := Load(write(t, `{"addr": "", "workers": 0}`))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("Load = %v; want an error wrapping ErrInvalid", err)
	}
	for _, want := range []string{"addr", "workers"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s: every invalid field should be reported", err, want)
		}
	}
}

func TestUnreadableFile(t *testing.T) {
	dir := t.TempDir() // exists, but a directory cannot be read as a file
	got, err := Load(dir)
	if err == nil {
		t.Fatalf("Load(a directory) = %+v, nil; want an error: only a missing file means Default", got)
	}
	if !strings.HasPrefix(err.Error(), "load config "+dir+": ") {
		t.Errorf("error = %q, want it to start with %q", err, "load config "+dir+": ")
	}
	if _, ok := errors.AsType[*fs.PathError](err); !ok {
		t.Errorf("error = %v, want it to wrap the *fs.PathError from reading", err)
	}
}
