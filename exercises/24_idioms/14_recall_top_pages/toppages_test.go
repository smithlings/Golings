package toppages

import (
	"slices"
	"testing"
)

func TestRank(t *testing.T) {
	cases := []struct {
		name string
		in   []Page
		want []Page
	}{
		{
			"ties by path",
			[]Page{{"/pricing", 40}, {"/docs", 40}, {"/blog", 90}, {"/about", 40}},
			[]Page{{"/blog", 90}, {"/about", 40}, {"/docs", 40}, {"/pricing", 40}},
		},
		{
			"all equal",
			[]Page{{"/c", 1}, {"/b", 1}, {"/a", 1}},
			[]Page{{"/a", 1}, {"/b", 1}, {"/c", 1}},
		},
		{
			"no ties",
			[]Page{{"/a", 3}, {"/b", 9}, {"/c", 5}},
			[]Page{{"/b", 9}, {"/c", 5}, {"/a", 3}},
		},
		{
			"two groups",
			[]Page{{"/z", 7}, {"/y", 2}, {"/x", 7}, {"/w", 2}},
			[]Page{{"/x", 7}, {"/z", 7}, {"/w", 2}, {"/y", 2}},
		},
		{"empty", nil, nil},
	}
	for _, c := range cases {
		got := slices.Clone(c.in)
		Rank(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: Rank(%v)\n got %v\nwant %v", c.name, c.in, got, c.want)
		}
	}
}
