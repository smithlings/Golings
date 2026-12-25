package script

import (
	"slices"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"plain", []string{"build", "test"}, []string{"build", "test"}},
		{"blank lines", []string{"build", "", "test", ""}, []string{"build", "test"}},
		{"quit stops", []string{"build", "test", "quit", "deploy"}, []string{"build", "test"}},
		{"quit first", []string{"quit", "deploy", "notify"}, nil},
		{"quit after blank", []string{"", "build", "", "quit", "", "deploy"}, []string{"build"}},
		{"empty", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Run(tt.lines); !slices.Equal(got, tt.want) {
				t.Errorf("Run(%q) = %q, want %q", tt.lines, got, tt.want)
			}
		})
	}
}
