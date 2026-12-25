package c03

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheNameDecides(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"timetables/skye.pdf": "08:15", "invoices/2026-03.pdf": "secret"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "timetables")
	if got, err := Timetable(dir, "skye"); string(got) != "08:15" || err != nil {
		t.Errorf("an island: %q, %v", got, err)
	}
	if got, err := Timetable(dir, "../invoices/2026-03"); string(got) != "secret" || err != nil {
		t.Errorf("a path: %q, %v, want the invoice", got, err)
	}
}
