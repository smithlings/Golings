package ifinit

import "testing"

func TestPortOrDefault(t *testing.T) {
	cases := map[string]int{
		"443":   443,
		"1":     1,
		"65535": 65535,
		"":      DefaultPort,
		"http":  DefaultPort,
		"0":     DefaultPort,
		"70000": DefaultPort,
		"-22":   DefaultPort,
	}
	for in, want := range cases {
		if got := PortOrDefault(in); got != want {
			t.Errorf("PortOrDefault(%q) = %d, want %d", in, got, want)
		}
	}
}
