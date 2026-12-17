package serve

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestGracefulShutdown(t *testing.T) {
	started := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		fmt.Fprint(w, "report ready")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- Run(ctx, NewServer(slow), ln) }()

	type response struct {
		body string
		err  error
	}
	got := make(chan response, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/report")
		if err != nil {
			got <- response{err: err}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		got <- response{string(body), err}
	}()

	<-started
	cancel() // like Ctrl-C while a request is in flight

	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("Run returned %v after a clean shutdown, want nil (ErrServerClosed is not a failure)", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return within 3s after ctx was cancelled, want it to stop")
	}
	if r := <-got; r.err != nil || r.body != "report ready" {
		t.Errorf("in-flight request got %q, %v. Shutdown should let it finish", r.body, r.err)
	}
}
