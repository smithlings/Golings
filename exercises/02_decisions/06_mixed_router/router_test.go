package router

import "testing"

func TestStatus(t *testing.T) {
	cases := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", 200},
		{"HEAD", "/health", 200},
		{"DELETE", "/health", 405},
		{"PUT", "/users/1", 405},
		{"GET", "/users/1", 200},
		{"POST", "/users/100", 200},
		{"GET", "/users/101", 404},
		{"GET", "/users/0", 404},
		{"GET", "/users/ada", 404},
		{"GET", "/users/+5", 404},
		{"GET", "/users/-5", 404},
		{"GET", "/users/", 404},
		{"GET", "/healthz", 404},
		{"GET", "/metrics", 404},
	}
	for _, c := range cases {
		if got := Status(c.method, c.path); got != c.want {
			t.Errorf("Status(%q, %q) = %d, want %d", c.method, c.path, got, c.want)
		}
	}
}
