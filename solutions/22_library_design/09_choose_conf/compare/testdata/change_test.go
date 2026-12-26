package conf

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseErrorFields(t *testing.T) {
	tests := []struct {
		name string
		in   string
		kind error
		line int
		text string
	}{
		{"no equals sign", "name = harbour\n  port 8080  \n", ErrSyntax, 2, "port 8080"},
		{"empty key", "# x\n\n= 8080\n", ErrSyntax, 3, "= 8080"},
		{"duplicate", "a = 1\nb = 2\n  a = 3  \n", ErrDuplicate, 3, "a = 3"},
	}
	for _, tt := range tests {
		_, err := Parse(strings.NewReader(tt.in))
		pe, ok := errors.AsType[*ParseError](err)
		if !ok {
			t.Errorf("%s: error %v is not a *ParseError", tt.name, err)
			continue
		}
		if pe.Line != tt.line || pe.Text != tt.text {
			t.Errorf("%s: Line = %d, Text = %q, want %d, %q", tt.name, pe.Line, pe.Text, tt.line, tt.text)
		}
		if !errors.Is(err, tt.kind) {
			t.Errorf("%s: error %v no longer matches %v with errors.Is", tt.name, err, tt.kind)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("line %d", tt.line)) {
			t.Errorf("%s: message %q does not name the line", tt.name, err)
		}
	}
}
