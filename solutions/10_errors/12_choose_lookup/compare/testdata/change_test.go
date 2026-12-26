package registry

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestFindChanged(t *testing.T) {
	r := NewRegistry(
		Service{Name: "billing", Addr: "billing.example.com:443", Enabled: true},
		Service{Name: "reports", Addr: "reports.example.com:443"},
		Service{Name: "legacy", Addr: "legacy.example.com:443", Enabled: true, Deprecated: true},
		Service{Name: "eu-only", Addr: "eu.example.com:443", Enabled: true, Blocked: true},
		Service{Name: "old-eu", Addr: "old.example.com:443", Enabled: true, Blocked: true, Deprecated: true},
	)
	all := []error{ErrNotFound, ErrDisabled, ErrBlocked, ErrDeprecated}
	tests := []struct {
		service string
		is      error
	}{
		{"billing", nil},
		{"search", ErrNotFound},
		{"reports", ErrDisabled},
		{"legacy", ErrDeprecated},
		{"eu-only", ErrBlocked},
		{"old-eu", ErrBlocked},
	}
	for _, tt := range tests {
		_, err := r.Find(tt.service)
		if tt.is == nil {
			if err != nil {
				t.Errorf("Find(%q) = %v, want nil", tt.service, err)
			}
			continue
		}
		wrapped := fmt.Errorf("gateway: %w", err)
		for _, k := range all {
			if got := errors.Is(wrapped, k); got != (k == tt.is) {
				t.Errorf("Find(%q): errors.Is(err, %v) = %v, want %v", tt.service, k, got, k == tt.is)
			}
		}
		if !strings.Contains(err.Error(), tt.service) {
			t.Errorf("Find(%q) message %q does not name the service", tt.service, err)
		}
	}
}
