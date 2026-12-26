package releases

import (
	"slices"
	"testing"
)

func TestSortNewestFirst(t *testing.T) {
	rs := []Release{
		{"cli", 1, 4},
		{"api", 2, 0},
		{"web", 1, 10},
		{"sdk", 2, 0},
		{"db", 1, 4},
	}
	SortNewestFirst(rs)
	want := []Release{
		{"api", 2, 0},
		{"sdk", 2, 0},
		{"web", 1, 10},
		{"cli", 1, 4},
		{"db", 1, 4},
	}
	if !slices.Equal(rs, want) {
		t.Errorf("got  %v\nwant %v\n(Major desc, Minor desc, Name asc)", rs, want)
	}
}
