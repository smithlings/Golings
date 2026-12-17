package breakitfirst

import "testing"

// row is one case: the input, and the cents it means or an error.
type row struct {
	in      string
	want    int
	wantErr bool
}

func TestParseCents(t *testing.T) {
	tests := []row{
		{in: "12.50", want: 1250},
		{in: "0.99", want: 99},
		{in: "7", want: 700},
		{in: " 3.05 ", want: 305},
		{in: "abc", wantErr: true},
	}
	check(t, tests)
}

func TestBreaking(t *testing.T) {
	if len(breaking) == 0 {
		t.Fatal("breaking_test.go has no rows: add an input that ParseCents gets wrong")
	}
	check(t, breaking)
}

// TestHidden covers the bugs your own rows may have missed. Read a failure
// as a hint: it names the kind of input, not the fix.
func TestHidden(t *testing.T) {
	tests := []struct {
		class string
		row
	}{
		{"one digit after the dot (tenths)", row{in: "12.5", want: 1250}},
		{"negative price (the sign applies to the cents too)", row{in: "-3.25", want: -325}},
		{"three digits after the dot", row{in: "1.999", wantErr: true}},
		{"a sign after the dot", row{in: "2.-5", wantErr: true}},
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

func check(t *testing.T, tests []row) {
	t.Helper()
	for _, tc := range tests {
		got, err := ParseCents(tc.in)
		switch {
		case tc.wantErr && err == nil:
			t.Errorf("ParseCents(%q) = %d, want an error", tc.in, got)
		case !tc.wantErr && err != nil:
			t.Errorf("ParseCents(%q) returned error %v, want %d", tc.in, err, tc.want)
		case !tc.wantErr && got != tc.want:
			t.Errorf("ParseCents(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
