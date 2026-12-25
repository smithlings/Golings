package settings

import (
	"os"
	"path/filepath"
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
