package ports

import (
	"slices"
	"testing"
)

func TestParseRange(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    []int
		wantErr bool
	}{
		{"single port", "443", []int{443}, false},
		{"range includes both ends", "8080-8082", []int{8080, 8081, 8082}, false},
		{"start after end", "9000-8000", nil, true},
		{"above 65535", "80-70000", nil, true},
		{"not a number", "http", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRange(tc.spec)
			if tc.wantErr {
				if err == nil {
					t.Errorf("ParseRange(%q) = %v, want an error", tc.spec, got)
				}
				return
			}
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("ParseRange(%q) = %v, %v, want %v and nil", tc.spec, got, err, tc.want)
			}
		})
	}
}
