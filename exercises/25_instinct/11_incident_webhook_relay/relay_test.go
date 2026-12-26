package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

// relayGoroutines counts goroutines running code from this package, other
// than the test itself.
func relayGoroutines() int {
	buf := make([]byte, 1<<20)
	n := 0
	for g := range strings.SplitSeq(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		if strings.Contains(g, "relay.(*Relay)") {
			n++
		}
	}
	return n
}

func TestPublish(t *testing.T) {
	secret := []byte("s3cret")
	var got []byte
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = io.ReadAll(r.Body)
		if r.Header.Get(SignatureHeader) != sign(secret, got) {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer ok.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer down.Close()
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusGone)
	}))
	defer gone.Close()
	// stalled accepts the request and never answers, like a partner whose
	// server hangs. release lets it go when the test ends.
	release := make(chan struct{})
	stalled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer stalled.Close()
	defer close(release)

	before := relayGoroutines()
	r := &Relay{Subscribers: []string{ok.URL, down.URL, gone.URL, stalled.URL}, Secret: secret}
	ev := Event{ID: "evt_1", Type: "order.paid", At: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC), Data: json.RawMessage(`{"order":1042}`)}

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- r.Publish(ctx, ev) }()
	var err error
	select {
	case err = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Publish had not returned 3s after its 300ms deadline: one subscriber never answers")
	}
	took := time.Since(start)

	if err == nil {
		t.Fatal("Publish = nil, want an error for the three subscribers that failed")
	}
	for _, s := range []struct{ name, url string }{{"down (503)", down.URL}, {"gone (410)", gone.URL}, {"stalled", stalled.URL}} {
		if !strings.Contains(err.Error(), s.url) {
			t.Errorf("Publish error does not mention the %s subscriber %s:\n%v", s.name, s.url, err)
		}
	}
	if strings.Contains(err.Error(), ok.URL+":") {
		t.Errorf("Publish error mentions the healthy subscriber %s:\n%v", ok.URL, err)
	}
	if took < 250*time.Millisecond {
		t.Errorf("Publish returned after %v, before the stalled subscriber had until its deadline", took)
	}
	var sent Event
	if json.Unmarshal(got, &sent) != nil || sent.ID != "evt_1" {
		t.Errorf("healthy subscriber received %q, want the event as JSON", got)
	}

	// Real time, not synctest: the subscribers are real HTTP servers.
	deadline := time.Now().Add(2 * time.Second)
	for relayGoroutines() > before && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := relayGoroutines() - before; n > 0 {
		t.Errorf("%d goroutines from Publish were still running 2s after it returned", n)
	}
}
