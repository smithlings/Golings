package loaders

import (
	"slices"
	"strings"
	"testing"
)

func TestPorts(t *testing.T) {
	got, err := Ports([]string{"80", "443", "8080"})
	if err != nil || !slices.Equal(got, []int{80, 443, 8080}) {
		t.Errorf("Ports = %v, %v", got, err)
	}
	if got, err := Ports(nil); err != nil || len(got) != 0 {
		t.Errorf("Ports(nil) = %v, %v", got, err)
	}
	bad := []struct {
		in   []string
		line string
	}{
		{[]string{"80", "http"}, "line 2"},
		{[]string{"0"}, "line 1"},
		{[]string{"80", "70000", "x"}, "line 2"},
		{[]string{"80", ""}, "line 2"},
	}
	for _, tt := range bad {
		_, err := Ports(tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.line) {
			t.Errorf("Ports(%q) error = %v, want one naming %s", tt.in, err, tt.line)
		}
	}
}

func TestWeights(t *testing.T) {
	got, err := Weights([]string{"1", "2.5", "0.001"})
	if err != nil || !slices.Equal(got, []float64{1, 2.5, 0.001}) {
		t.Errorf("Weights = %v, %v", got, err)
	}
	bad := []struct {
		in   []string
		line string
	}{
		{[]string{"1", "heavy"}, "line 2"},
		{[]string{"0"}, "line 1"},
		{[]string{"1", "-2"}, "line 2"},
		{[]string{"1", "2", "NaN"}, "line 3"},
		{[]string{"nan"}, "line 1"},
		{[]string{"+Inf"}, "line 1"},
		{[]string{"1", "Inf"}, "line 2"},
		{[]string{"-Inf"}, "line 1"},
		{[]string{"infinity"}, "line 1"},
	}
	for _, tt := range bad {
		_, err := Weights(tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.line) {
			t.Errorf("Weights(%q) error = %v, want one naming %s", tt.in, err, tt.line)
		}
	}
}
