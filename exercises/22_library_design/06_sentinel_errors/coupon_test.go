package coupon

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// status is what a caller's HTTP handler does with Redeem's errors.
func status(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrUnknown):
		return http.StatusNotFound
	case errors.Is(err, ErrExpired):
		return http.StatusGone
	default:
		return http.StatusInternalServerError
	}
}

func TestRedeem(t *testing.T) {
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		code        string
		wantPercent int
		wantStatus  int
	}{
		{"WINTER10", 10, http.StatusOK},
		{"SPRING25", 0, http.StatusGone},
		{"SUMMER50", 0, http.StatusNotFound},
	}
	for _, tt := range tests {
		p, err := Redeem(tt.code, now)
		if p != tt.wantPercent {
			t.Errorf("Redeem(%q) = %d%%, want %d%%", tt.code, p, tt.wantPercent)
		}
		if got := status(err); got != tt.wantStatus {
			t.Errorf("Redeem(%q) error %q maps to %d, want %d: the caller's errors.Is does not match it. %%v turns a sentinel into plain text, and a fresh errors.New with the same message is a different value", tt.code, err, got, tt.wantStatus)
		}
		if err != nil && !strings.Contains(err.Error(), tt.code) {
			t.Errorf("Redeem(%q) error %q does not name the code", tt.code, err)
		}
	}
}
