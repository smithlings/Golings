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

// BenchmarkTruncate lets the runner compare your speed and memory with the
// reference's at each stage.
func BenchmarkTruncate(b *testing.B) {
	for b.Loop() {
		Truncate("Wireless keyboard with numeric pad", 20)
	}
}
