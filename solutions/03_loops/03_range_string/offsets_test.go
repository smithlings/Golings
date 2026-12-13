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
