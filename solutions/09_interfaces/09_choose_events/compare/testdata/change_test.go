package audit

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import "testing"

func TestLedger(t *testing.T) {
	tests := []struct {
		name string
		e    Event
		want int
	}{
		{"signup", NewSignup("alice"), 0},
		{"purchase", NewPurchase("alice", 1250), -1250},
		{"refund", NewRefund("alice", 1250), 1250},
		{"free purchase", NewPurchase("alice", 0), 0},
	}
	for _, tt := range tests {
		if got := Ledger(tt.e); got != tt.want {
			t.Errorf("%s: Ledger = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestNeedsReview(t *testing.T) {
	tests := []struct {
		name string
		e    Event
		want bool
	}{
		{"signup", NewSignup("alice"), false},
		{"small purchase", NewPurchase("alice", 1250), false},
		{"purchase at the limit", NewPurchase("alice", 50000), false},
		{"big purchase", NewPurchase("alice", 50001), true},
		{"small refund", NewRefund("alice", 1250), false},
		{"refund at the limit", NewRefund("alice", 10000), false},
		{"big refund", NewRefund("alice", 10001), true},
		{"purchase between the limits", NewPurchase("alice", 20000), false},
	}
	for _, tt := range tests {
		if got := NeedsReview(tt.e); got != tt.want {
			t.Errorf("%s: NeedsReview = %v, want %v", tt.name, got, tt.want)
		}
	}
}
