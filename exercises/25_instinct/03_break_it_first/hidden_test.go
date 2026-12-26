//go:build !original

package breakitfirst

import "testing"

// TestHidden covers the bugs your own rows may have missed. Read a failure
// as a hint: it names the kind of input, not the fix.
func TestHidden(t *testing.T) {
	if len(breaking) == len(rowsOriginalPasses(t)) {
		t.Skip("first add a row to breaking_test.go that the original ParseCents gets wrong. Then this test shows the bugs you have not found")
	}
	tests := []struct {
		class string
		row
	}{
		{"one digit after the dot (tenths)", row{in: "12.5", want: 1250}},
		{"negative price (the sign applies to the cents too)", row{in: "-3.25", want: -325}},
		{"negative price of less than one", row{in: "-0.50", want: -50}},
		{"negative price of a few cents", row{in: "-0.05", want: -5}},
		{"more cents than an int can hold", row{in: "92233720368547758.08", wantErr: true}},
		{"three digits after the dot", row{in: "1.999", wantErr: true}},
		{"a sign after the dot", row{in: "2.-5", wantErr: true}},
		{"a plus sign", row{in: "+5", wantErr: true}},
		{"a dot with nothing after it", row{in: "4.", wantErr: true}},
	}
	for _, tc := range tests {
		got, err := ParseCents(tc.in)
		switch {
		case tc.wantErr && err == nil:
			t.Errorf("hidden: %s: ParseCents(%q) = %d, want an error", tc.class, tc.in, got)
		case !tc.wantErr && err != nil:
			t.Errorf("hidden: %s: ParseCents(%q) returned error %v, want %d", tc.class, tc.in, err, tc.want)
		case !tc.wantErr && got != tc.want:
			t.Errorf("hidden: %s: ParseCents(%q) = %d, want %d", tc.class, tc.in, got, tc.want)
		}
	}
}
