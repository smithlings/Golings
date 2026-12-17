package switchcases

import "testing"

func TestIsSafeMethod(t *testing.T) {
	cases := map[string]bool{
		"GET": true, "HEAD": true, "OPTIONS": true, "TRACE": true,
		"POST": false, "PUT": false, "DELETE": false, "PATCH": false,
		"get": false, // methods are case-sensitive
	}
	for method, want := range cases {
		if got := IsSafeMethod(method); got != want {
			t.Errorf("IsSafeMethod(%q) = %v, want %v: an empty case does not fall through to the next one; it matches, does nothing and leaves the switch", method, got, want)
		}
	}
}
