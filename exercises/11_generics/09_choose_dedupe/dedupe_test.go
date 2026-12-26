package dedupe

import (
	"slices"
	"testing"
)

func TestUniqueTags(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"empty", nil, nil},
		{"no repeats", []string{"go", "rust"}, []string{"go", "rust"}},
		{"repeat", []string{"go", "rust", "go"}, []string{"go", "rust"}},
		{"first stays", []string{"b", "a", "b", "a", "c"}, []string{"b", "a", "c"}},
		{"all the same", []string{"x", "x", "x"}, []string{"x"}},
		{"case matters here", []string{"Go", "go"}, []string{"Go", "go"}},
	}
	for _, tt := range tests {
		if got := UniqueTags(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("%s: UniqueTags(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestUniqueIDs(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", nil, nil},
		{"no repeats", []int{3, 1, 2}, []int{3, 1, 2}},
		{"repeat", []int{1, 2, 1}, []int{1, 2}},
		{"first stays", []int{9, 4, 9, 4, 7}, []int{9, 4, 7}},
		{"zero is an id", []int{0, 0, 5}, []int{0, 5}},
	}
	for _, tt := range tests {
		if got := UniqueIDs(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("%s: UniqueIDs(%v) = %v, want %v", tt.name, tt.in, got, tt.want)
		}
	}
}
