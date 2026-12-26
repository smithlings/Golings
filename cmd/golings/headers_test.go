package main

import (
	"slices"
	"strings"
	"testing"
)

func TestHeader(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"marker skipped", "// I AM NOT DONE\n\n// Idea.\n// Done when: x.\npackage p\n", []string{"// Idea.", "// Done when: x."}},
		{"solution", "// Idea.\npackage p\n", []string{"// Idea."}},
		{"build line kept out", "//go:build stage2\n// Idea.\npackage p\n", []string{"// Idea."}},
		{"blank line ends it", "// Licence.\n\n// Idea.\npackage p\n", []string{"// Idea."}},
		{"no header", "package p\n", []string{}},
	}
	for _, c := range cases {
		lines := strings.Split(c.src, "\n")
		start, end, ok := header(lines)
		if !ok {
			t.Errorf("%s: no package clause found", c.name)
			continue
		}
		if got := lines[start:end]; !slices.Equal(got, c.want) {
			t.Errorf("%s: header = %q, want %q", c.name, got, c.want)
		}
	}
	if _, _, ok := header([]string{"// only a comment"}); ok {
		t.Error("header found a package clause in a file without one")
	}
}
