package session

import (
	"testing"
	"time"
)

func TestExpiry(t *testing.T) {
	store := NewStore(2 * time.Second)
	store.Add("sess-7f3a")

	time.Sleep(1500 * time.Millisecond)
	if !store.Valid("sess-7f3a") {
		t.Error("session expired after 1.5s, want it valid for 2s")
	}

	time.Sleep(1500 * time.Millisecond)
	if store.Valid("sess-7f3a") {
		t.Error("session still valid after 3s, want it expired after 2s")
	}
}
