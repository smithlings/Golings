package dedupe

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"slices"
	"testing"
)

func TestUniqueTagsChanged(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"empty", nil, nil},
		{"plain repeat", []string{"go", "rust", "go"}, []string{"go", "rust"}},
		{"case", []string{"Go", "go", "GO"}, []string{"Go"}},
		{"spaces", []string{" go", "go ", "rust"}, []string{"go", "rust"}},
		{"first spelling is kept", []string{"Rust", "go", "RUST"}, []string{"Rust", "go"}},
		{"empty tags", []string{"", "  ", "go"}, []string{"go"}},
		{"only empty", []string{" ", ""}, nil},
		{"inner spaces count", []string{"web app", "webapp"}, []string{"web app", "webapp"}},
	}
	for _, tt := range tests {
		if got := UniqueTags(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("%s: UniqueTags(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestUniqueIDsUnchanged(t *testing.T) {
	if got, want := UniqueIDs([]int{0, 1, 0, 2, 1}), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("UniqueIDs = %v, want %v", got, want)
	}
}
