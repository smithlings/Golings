package fuzzfoundit

import (
	"slices"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		fields []string
		want   string
	}{
		{[]string{"alice", "login", "ok"}, "alice,login,ok"},
		{[]string{"bob", "rename", "Smith, Bob"}, `bob,rename,Smith\, Bob`},
		{[]string{"", "x"}, ",x"},
	}
	for _, tc := range tests {
		if got := Encode(tc.fields); got != tc.want {
			t.Errorf("Encode(%q) = %q, want %q", tc.fields, got, tc.want)
		}
		if got := Decode(tc.want); !slices.Equal(got, tc.fields) {
			t.Errorf("Decode(%q) = %q, want %q", tc.want, got, tc.fields)
		}
	}
}

// FuzzRoundTrip checks that any two fields come back from Decode exactly
// as they went into Encode.
func FuzzRoundTrip(f *testing.F) {
	f.Add("alice", "login")
	f.Add("Smith, Bob", "rename")
	f.Add("Zoë", "caf\xe9") // the second field is Latin-1, not UTF-8
	f.Fuzz(func(t *testing.T, user, action string) {
		in := []string{user, action}
		line := Encode(in)
		if out := Decode(line); !slices.Equal(out, in) {
			t.Errorf("Decode(Encode(%q)) = %q via line %q", in, out, line)
		}
	})
}
