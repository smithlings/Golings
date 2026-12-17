package loaders

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"slices"
	"strings"
	"testing"
)

func TestWeightsSkipsNotes(t *testing.T) {
	in := []string{"# weights, kg", "1.5", "", "  2.5 ", "   ", "#0", "0.5"}
	got, err := Weights(in)
	if err != nil || !slices.Equal(got, []float64{1.5, 2.5, 0.5}) {
		t.Errorf("Weights(%q) = %v, %v, want [1.5 2.5 0.5]", in, got, err)
	}
}

func TestWeightsReportsEveryBadLine(t *testing.T) {
	in := []string{"1", "heavy", "# note", "NaN", "2", "-3"}
	_, err := Weights(in)
	if err == nil {
		t.Fatalf("Weights(%q) returned no error", in)
	}
	for _, line := range []string{"line 2", "line 4", "line 6"} {
		if !strings.Contains(err.Error(), line) {
			t.Errorf("Weights(%q) error = %q, want it to name %s", in, err, line)
		}
	}
	if strings.Contains(err.Error(), "line 3") || strings.Contains(err.Error(), "line 5") {
		t.Errorf("Weights(%q) error = %q, names a line that is fine", in, err)
	}
}

func TestPortsStayStrict(t *testing.T) {
	for _, in := range [][]string{{"80", "# web"}, {"80", ""}, {"80", " 443"}} {
		if got, err := Ports(in); err == nil {
			t.Errorf("Ports(%q) = %v, want an error: the port list is written by a program, not a person", in, got)
		}
	}
	_, err := Ports([]string{"80", "x", "y"})
	if err == nil || !strings.Contains(err.Error(), "line 2") || strings.Contains(err.Error(), "line 3") {
		t.Errorf("Ports error = %v, want it to stop at line 2", err)
	}
	if got, err := Ports([]string{"80", "8080"}); err != nil || !slices.Equal(got, []int{80, 8080}) {
		t.Errorf("Ports = %v, %v", got, err)
	}
}
