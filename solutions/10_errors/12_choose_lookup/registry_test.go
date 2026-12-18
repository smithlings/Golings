package registry

import (
	"errors"
	"strings"
	"testing"
)

func TestFind(t *testing.T) {
	r := NewRegistry(
		Service{Name: "billing", Addr: "billing.example.com:443", Enabled: true},
		Service{Name: "reports", Addr: "reports.example.com:443"},
	)
	tests := []struct {
		name    string
		service string
		addr    string
		is      error
		not     error
	}{
		{"enabled", "billing", "billing.example.com:443", nil, nil},
		{"unknown", "search", "", ErrNotFound, ErrDisabled},
		{"switched off", "reports", "", ErrDisabled, ErrNotFound},
	}
	for _, tt := range tests {
		s, err := r.Find(tt.service)
		if tt.is == nil {
			if err != nil || s.Addr != tt.addr {
				t.Errorf("%s: Find(%q) = %v, %v, want %s, nil", tt.name, tt.service, s, err, tt.addr)
			}
			continue
		}
		if !errors.Is(err, tt.is) {
			t.Errorf("%s: Find(%q) error = %v, want one that is %v", tt.name, tt.service, err, tt.is)
			continue
		}
		if errors.Is(err, tt.not) {
			t.Errorf("%s: Find(%q) error = %v, must not be %v", tt.name, tt.service, err, tt.not)
		}
		if !strings.Contains(err.Error(), tt.service) {
			t.Errorf("%s: Find(%q) message %q does not name the service", tt.name, tt.service, err)
		}
		if s != (Service{}) {
			t.Errorf("%s: Find(%q) returned %v with an error, want the zero Service", tt.name, tt.service, s)
		}
	}
}
