package tags

import (
	"slices"
	"testing"
)

func TestUniqueTags(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"go, cli,go , testing, cli", []string{"cli", "go", "testing"}},
		{", web,,", []string{"web"}},
		{"", []string{}},
	}
	for _, c := range cases {
		got := UniqueTags(c.in)
		if !slices.Equal(got, c.want) {
			t.Errorf("UniqueTags(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
