package audit

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		e    Event
		want string
	}{
		{"signup", NewSignup("alice"), "alice signed up"},
		{"purchase", NewPurchase("alice", 1250), "alice bought for 12.50"},
		{"small purchase", NewPurchase("bob", 5), "bob bought for 0.05"},
		{"refund", NewRefund("alice", 1250), "alice was refunded 12.50"},
		{"round refund", NewRefund("carol", 10000), "carol was refunded 100.00"},
	}
	for _, tt := range tests {
		if got := Describe(tt.e); got != tt.want {
			t.Errorf("%s: Describe = %q, want %q", tt.name, got, tt.want)
		}
	}
}
