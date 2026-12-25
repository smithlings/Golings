package conf

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	in := `# the tool's settings

name = harbour
  port=8080  
motd = hello = world

# end
`
	want := map[string]string{"name": "harbour", "port": "8080", "motd": "hello = world"}
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("Parse = %v, want %v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want error
		line string
	}{
		{"no equals sign", "name = harbour\nport 8080\n", ErrSyntax, "line 2"},
		{"empty key", "# x\n= 8080\n", ErrSyntax, "line 2"},
		{"duplicate", "a = 1\nb = 2\n  a = 3  \n", ErrDuplicate, "line 3"},
	}
	for _, tt := range tests {
		_, err := Parse(strings.NewReader(tt.in))
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: error %v does not match %v with errors.Is", tt.name, err, tt.want)
			continue
		}
		if !strings.Contains(err.Error(), tt.line) {
			t.Errorf("%s: error %q does not name %q", tt.name, err, tt.line)
		}
	}
}
