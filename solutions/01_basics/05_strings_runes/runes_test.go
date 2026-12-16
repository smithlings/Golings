package runes

import "testing"

func TestLength(t *testing.T) {
	cases := map[string]int{"gopher": 6, "café": 4, "日本語": 3, "": 0}
	for in, want := range cases {
		if got := Length(in); got != want {
			t.Errorf("Length(%q) = %d, want %d characters", in, got, want)
		}
	}
}

func TestInitial(t *testing.T) {
	cases := map[string]string{"gopher": "g", "Émile": "É", "日本": "日", "": ""}
	for in, want := range cases {
		if got := Initial(in); got != want {
			t.Errorf("Initial(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInitialIdiomatic(t *testing.T) {
	cases := map[string]string{"gopher": "g", "Émile": "É", "日本": "日", "": ""}
	for in, want := range cases {
		if got := InitialIdiomatic(in); got != want {
			t.Errorf("InitialIdiomatic(%q) = %q, want %q", in, got, want)
		}
	}
}
