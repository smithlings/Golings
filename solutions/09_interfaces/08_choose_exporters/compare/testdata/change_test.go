package export

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRegister(t *testing.T) {
	Register("md", func(w io.Writer, rows [][]string) error {
		for i, row := range rows {
			if _, err := io.WriteString(w, "| "+strings.Join(row, " | ")+" |\n"); err != nil {
				return err
			}
			if i == 0 {
				if _, err := io.WriteString(w, "| --- |\n"); err != nil {
					return err
				}
			}
		}
		return nil
	})
	var b strings.Builder
	if err := Write(&b, "md", [][]string{{"id", "title"}, {"1", "Intro"}}); err != nil {
		t.Fatalf("Write(md) = %v, want nil", err)
	}
	if want := "| id | title |\n| --- |\n| 1 | Intro |\n"; b.String() != want {
		t.Errorf("Write(md) wrote %q, want %q", b.String(), want)
	}
}

func TestRegisterKeepsBuiltIns(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, "csv", [][]string{{"a", "b"}}); err != nil || b.String() != "a,b\n" {
		t.Errorf("Write(csv) = %q, %v, want %q, nil", b.String(), err, "a,b\n")
	}
	if err := Write(&b, "yaml", nil); !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("Write(yaml) = %v, want ErrUnknownFormat", err)
	}
}

func TestRegisterTwice(t *testing.T) {
	noop := func(io.Writer, [][]string) error { return nil }
	for _, name := range []string{"csv", "again"} {
		func() {
			defer func() {
				if name == "csv" && recover() == nil {
					t.Errorf("Register(%q) did not panic for a taken name", name)
				}
			}()
			Register(name, noop)
		}()
	}
	defer func() {
		if recover() == nil {
			t.Error("Register(again) twice did not panic")
		}
	}()
	Register("again", noop)
}
