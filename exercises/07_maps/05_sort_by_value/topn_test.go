package topn

import (
	"slices"
	"testing"
)

func TestTopN(t *testing.T) {
	levels := map[string]int{"error": 12, "warn": 30, "info": 30, "debug": 4, "fatal": 1}
	routes := map[string]int{"/orders": 7, "/health": 90, "/login": 7, "/cart": 7, "/search": 15}
	cases := []struct {
		name   string
		counts map[string]int
		n      int
		want   []string
	}{
		{"levels, top 3", levels, 3, []string{"info", "warn", "error"}},
		{"levels, more than there are", levels, 10, []string{"info", "warn", "error", "debug", "fatal"}},
		{"routes, three-way tie cut", routes, 4, []string{"/health", "/search", "/cart", "/login"}},
		{"routes, top 1", routes, 1, []string{"/health"}},
		{"all equal", map[string]int{"c": 2, "a": 2, "b": 2}, 2, []string{"a", "b"}},
		{"one word", map[string]int{"only": 1}, 5, []string{"only"}},
		{"empty map", map[string]int{}, 3, []string{}},
		{"n is zero", levels, 0, []string{}},
		{"n is negative", levels, -1, []string{}},
	}
	for _, c := range cases {
		if got := TopN(c.counts, c.n); !slices.Equal(got, c.want) {
			t.Errorf("%s: TopN(%v, %d) = %q, want %q (count desc, then alphabetical)", c.name, c.counts, c.n, got, c.want)
		}
	}
}
