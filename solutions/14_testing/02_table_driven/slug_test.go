package slug

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"one word", "golang", "golang"},
		{"capitals", "Go Modules", "go-modules"},
		{"punctuation between words", "Hello, World", "hello-world"},
		{"edges", "  Why Go? ", "why-go"},
		{"digits", "Go 1.27 released", "go-1-27-released"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.title); got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.title, got, tc.want)
			}
		})
	}
}
