package aliasing

import (
	"slices"
	"testing"
)

func TestWithArgDoesNotAlias(t *testing.T) {
	base := make([]string, 0, 8)
	base = append(base, "git", "log")

	oneline := WithArg(base, "--oneline")
	stat := WithArg(base, "--stat")

	if want := []string{"git", "log", "--oneline"}; !slices.Equal(oneline, want) {
		t.Errorf("first command = %v, want %v: base had spare capacity, so both appends wrote the same slot of its array and the second overwrote the first", oneline, want)
	}
	if want := []string{"git", "log", "--stat"}; !slices.Equal(stat, want) {
		t.Errorf("second command = %v, want %v", stat, want)
	}
}
