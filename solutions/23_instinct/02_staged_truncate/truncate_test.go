package stagedtruncate

import "testing"

func TestTruncate(t *testing.T) {
	tests := []struct {
		name  string
		width int
		want  string
	}{
		{"Mouse", 10, "Mouse"},
		{"Headphones", 10, "Headphones"},
		{"Wireless keyboard", 10, "Wireles..."},
		{"Thunderbolt dock", 8, "Thund..."},
		{"Monitor arm", 10, "Monitor..."},
	}
	for _, tc := range tests {
		if got := Truncate(tc.name, tc.width); got != tc.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tc.name, tc.width, got, tc.want)
		}
	}
}
