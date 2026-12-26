package export

import (
	"errors"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	rows := [][]string{{"id", "title"}, {"1", "Intro, part 1"}, {"2", "Basics"}}
	tests := []struct {
		format string
		want   string
	}{
		{"csv", "id,title\n1,\"Intro, part 1\"\n2,Basics\n"},
		{"tsv", "id\ttitle\n1\tIntro, part 1\n2\tBasics\n"},
		{"json", `[["id","title"],["1","Intro, part 1"],["2","Basics"]]` + "\n"},
	}
	for _, tt := range tests {
		var b strings.Builder
		if err := Write(&b, tt.format, rows); err != nil {
			t.Errorf("Write(%q) = %v, want nil", tt.format, err)
			continue
		}
		if got := b.String(); got != tt.want {
			t.Errorf("Write(%q) wrote %q, want %q", tt.format, got, tt.want)
		}
	}
}

func TestWriteSingleRowAndNone(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, "tsv", [][]string{{"only", "row"}}); err != nil || b.String() != "only\trow\n" {
		t.Errorf("Write(tsv, one row) wrote %q, %v, want %q, nil", b.String(), err, "only\trow\n")
	}
	b.Reset()
	if err := Write(&b, "tsv", nil); err != nil || b.String() != "" {
		t.Errorf("Write(tsv, no rows) wrote %q, %v, want nothing", b.String(), err)
	}
}

func TestWriteUnknown(t *testing.T) {
	var b strings.Builder
	err := Write(&b, "xml", [][]string{{"a"}})
	if !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("Write(xml) = %v, want ErrUnknownFormat", err)
	}
	if !strings.Contains(err.Error(), "xml") {
		t.Errorf("Write(xml) message %q does not name the format", err)
	}
	if b.Len() != 0 {
		t.Errorf("Write(xml) wrote %q, want nothing", b.String())
	}
}
