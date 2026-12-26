package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"testing/synctest"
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

func TestServeErrorReturnsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		closed, conn := pipeListener()
		defer conn.Close()
		closed.Close()
		stopped := make(chan error, 1)
		go func() { stopped <- Run(ctx, NewServer(http.NotFoundHandler()), closed) }()
		select {
		case err := <-stopped:
			if !errors.Is(err, net.ErrClosed) {
				t.Errorf("Run on a closed listener = %v, want the error from Serve", err)
			}
		case <-time.After(time.Minute):
			t.Error("Run on a closed listener was still waiting after a minute, want the error from Serve at once")
		}
	})
}

func TestShutdownGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started, release := make(chan struct{}), make(chan struct{})
		srv := NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			close(started)
			<-release // a request that does not end by itself
		}))
		ln, conn := pipeListener()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		stopped := make(chan error, 1)
		go func() { stopped <- Run(ctx, srv, ln) }()
		fmt.Fprint(conn, "GET /report HTTP/1.1\r\nHost: example.com\r\n\r\n")

		<-started
		cancel()
		cancelled := time.Now()
		select {
		case err := <-stopped:
			if took := time.Since(cancelled); took != 10*time.Second {
				t.Errorf("Run gave up on a stuck request after %v, want 10s", took)
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Run = %v with a stuck request, want context.DeadlineExceeded", err)
			}
		case <-time.After(time.Minute):
			t.Error("Run was still waiting for a stuck request after a minute, want it to give up after 10s")
		}
		close(release)
		conn.Close()
		srv.Close()
	})
}

// pipe is a listener that accepts one connection, held in memory, so the
// tests above can run on synctest's clock.
type pipe struct {
	conns  chan net.Conn
	closed context.Context
	close  context.CancelFunc
}

func pipeListener() (net.Listener, net.Conn) {
	client, server := net.Pipe()
	p := &pipe{conns: make(chan net.Conn, 1)}
	p.closed, p.close = context.WithCancel(context.Background())
	p.conns <- server
	return p, client
}

func (p *pipe) Accept() (net.Conn, error) {
	if p.closed.Err() != nil {
		return nil, net.ErrClosed
	}
	select {
	case conn := <-p.conns:
		return conn, nil
	case <-p.closed.Done():
		return nil, net.ErrClosed
	}
}

func (p *pipe) Close() error   { p.close(); return nil }
func (p *pipe) Addr() net.Addr { return &net.UnixAddr{Name: "pipe", Net: "pipe"} }
