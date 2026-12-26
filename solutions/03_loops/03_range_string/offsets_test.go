package offsets

import (
	"slices"
	"testing"
)

func TestOffsets(t *testing.T) {
	cases := []struct {
		s      string
		target rune
		want   []int
	}{
		{"a,b,c", ',', []int{1, 3}},
		{"café crème", 'è', []int{8}},
		{"résumé", 'é', []int{1, 6}},
		{"日本語", '本', []int{3}},
		{"gopher", 'x', nil},
	}
	for _, c := range cases {
		got := Offsets(c.s, c.target)
		if !slices.Equal(got, c.want) {
			t.Errorf("Offsets(%q, %q) = %v, want %v", c.s, c.target, got, c.want)
		}
		for _, i := range got {
			if !slices.Contains([]rune(c.s[i:]), c.target) {
				t.Errorf("offset %d in %q does not start at %q", i, c.s, c.target)
			}
		}
	}
}

func TestCut(t *testing.T) {
	cases := []struct {
		s     string
		limit int
		want  string
	}{
		{"gopher", 4, "goph"},
		{"gopher", 6, "gopher"},
		{"gopher", 60, "gopher"},
		{"café", 5, "café"},  // é is byte 3 and byte 4
		{"café", 4, "caf"},   // half an é does not count
		{"cafés", 5, "café"}, // the cut falls right after the é
		{"cafés", 4, "caf"},  // the é does not fit, so the s is not the beginning any more
		{"日本語", 8, "日本"},     // 3 bytes per character
		{"日本語", 2, ""},       // not even one fits
		{"résumé", 0, ""},
	}
	for _, c := range cases {
		if got := Cut(c.s, c.limit); got != c.want {
			t.Errorf("Cut(%q, %d) = %q, want %q", c.s, c.limit, got, c.want)
		}
	}
}
