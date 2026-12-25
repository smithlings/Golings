package settings

import (
	"maps"
	"testing"
)

func TestFor(t *testing.T) {
	tests := []struct {
		env  string
		want map[string]string
	}{
		{"staging", map[string]string{"port": "8080", "log_level": "debug", "region": "eu-central-1"}},
		{"prod", map[string]string{"port": "443", "log_level": "info", "region": "eu-west-1"}},
		{"dev", map[string]string{"port": "8080", "log_level": "info", "region": "eu-west-1"}},
		{"staging", map[string]string{"port": "8080", "log_level": "debug", "region": "eu-central-1"}},
	}
	// The cases run in order on purpose: each one must be right whatever
	// was asked for before it.
	for _, tt := range tests {
		if got := For(tt.env); !maps.Equal(got, tt.want) {
			t.Errorf("For(%q) = %v, want %v", tt.env, got, tt.want)
		}
	}
}

func TestCallerEditsStayLocal(t *testing.T) {
	cfg := For("prod")
	cfg["port"] = "1"
	cfg["extra"] = "yes"
	want := map[string]string{"port": "443", "log_level": "info", "region": "eu-west-1"}
	if got := For("prod"); !maps.Equal(got, want) {
		t.Errorf("For(\"prod\") after the caller edited an earlier result = %v, want %v", got, want)
	}
	want = map[string]string{"port": "8080", "log_level": "info", "region": "eu-west-1"}
	if got := For("dev"); !maps.Equal(got, want) {
		t.Errorf("For(\"dev\") = %v, want %v", got, want)
	}
}
