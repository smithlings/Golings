package variables

import "testing"

func TestDefaults(t *testing.T) {
	retries, endpoint, verbose := Defaults()
	if retries != 0 {
		t.Errorf("retries = %d, want the zero value of int, 0", retries)
	}
	if endpoint != "https://api.example.com" {
		t.Errorf("endpoint = %q, want %q", endpoint, "https://api.example.com")
	}
	if verbose {
		t.Errorf("verbose = true, want the zero value of bool, false")
	}
}
