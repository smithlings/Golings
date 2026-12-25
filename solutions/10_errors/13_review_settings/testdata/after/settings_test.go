package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings")
	if err := os.WriteFile(path, []byte("currency=CHF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if want := (Settings{Currency: "CHF", FreeShippingFrom: 5000}); err != nil || got != want {
		t.Errorf("Load = %+v, %v, want %+v", got, err, want)
	}
}

func TestLoadMissingNamesTheFile(t *testing.T) {
	_, err := Load("nowhere/settings")
	if err == nil || !strings.Contains(err.Error(), "nowhere/settings") {
		t.Errorf("got %v, want an error that names the file", err)
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings")
	want := Settings{Currency: "CHF", FreeShippingFrom: 8000}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(f, want); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != want {
		t.Errorf("Load after Save = %+v, %v, want %+v", got, err, want)
	}
}
