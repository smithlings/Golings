package c06

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func read(t *testing.T, text string) ([]Result, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "results.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return ReadResults(f)
}

func TestEndsAtACleanEnd(t *testing.T) {
	got, err := read(t, `{"patient":"Ana","value":5}`+"\n"+`{"patient":"Tom","value":7}`+"\n")
	if err != nil || len(got) != 2 || got[1] != (Result{"Tom", 7}) {
		t.Errorf("got %v, %v", got, err)
	}
	if got, err := read(t, ""); err != nil || len(got) != 0 {
		t.Errorf("empty file: %v, %v", got, err)
	}
}

func TestReportsACutFile(t *testing.T) {
	if _, err := read(t, `{"patient":"Ana","value":5}`+"\n"+`{"patient":"To`); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("got %v", err)
	}
}
