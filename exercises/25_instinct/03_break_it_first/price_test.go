package breakitfirst

import (
	"fmt"
	"testing"
)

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
	for i, tc := range breaking {
		t.Run(fmt.Sprintf("row%d", i+1), func(t *testing.T) { check(t, []row{tc}) })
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
