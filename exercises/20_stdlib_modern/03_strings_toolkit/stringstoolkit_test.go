package stringstoolkit

import (
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	got := Words("  go \t vet   ./... ")
	if want := []string{"go", "vet", "./..."}; !slices.Equal(got, want) {
		t.Errorf("Words = %q, want %q", got, want)
	}
}

func TestParseHeader(t *testing.T) {
	cases := []struct {
		line, name, value string
		ok                bool
	}{
		{"Content-Type: application/json", "Content-Type", "application/json", true},
		{"Location: https://go.dev/doc", "Location", "https://go.dev/doc", true},
		{"Host:example.com", "Host", "example.com", true},
		{"  Accept :   text/html \t", "Accept", "text/html", true},
		{"X-Empty:", "X-Empty", "", true},
		{"not a header", "", "", false},
	}
	for _, c := range cases {
		name, value, ok := ParseHeader(c.line)
		if name != c.name || value != c.value || ok != c.ok {
			t.Errorf("ParseHeader(%q) = %q, %q, %v; want %q, %q, %v", c.line, name, value, ok, c.name, c.value, c.ok)
		}
	}
}
