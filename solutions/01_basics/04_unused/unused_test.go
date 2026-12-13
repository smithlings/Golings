package unused

import "testing"

func TestFirstWord(t *testing.T) {
	cases := map[string]string{
		"go build ./...": "go",
		"vet":            "vet",
		"":               "",
	}
	for in, want := range cases {
		if got := FirstWord(in); got != want {
			t.Errorf("FirstWord(%q) = %q, want %q", in, got, want)
		}
	}
}
