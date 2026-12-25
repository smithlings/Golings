package c02

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// counted counts the connections of a client that are open.
type counted struct {
	net.Conn
	open   *atomic.Int64
	closed atomic.Bool
}

func (c *counted) Close() error {
	if !c.closed.Swap(true) {
		c.open.Add(-1)
	}
	return c.Conn.Close()
}

// battery calls Battery for 100 bikes, one after the other, with a program that
// goes on for an hour after that. It returns the connections still open then.
func battery(t *testing.T, path string, timeout time.Duration) (open int64) {
	synctest.Test(t, func(t *testing.T) {
		srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/battery/12" {
				io.WriteString(w, `{"percent": 80}`)
				return
			}
			http.Error(w, "bike is out of reach", http.StatusGatewayTimeout)
		}))
		client := srv.Client()
		tr := client.Transport.(*http.Transport)
		tr.ResponseHeaderTimeout = 10 * time.Second
		client.Timeout = timeout
		var n atomic.Int64
		dial := tr.DialContext
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := dial(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			n.Add(1)
			return &counted{Conn: conn, open: &n}, nil
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c := &Client{base: srv.URL, http: client}
		for range 100 {
			if _, err := c.Battery(ctx, path); (err == nil) != (path == "12") {
				t.Fatalf("Battery(%s): %v", path, err)
			}
			synctest.Wait()
		}
		time.Sleep(time.Hour)
		open = n.Load()
	})
	return open
}

func TestConnectionsStayOpenAfterAnErrorStatus(t *testing.T) {
	if n := battery(t, "12", 0); n > 1 {
		t.Errorf("after 100 good answers %d connections are open, want one that is used again", n)
	}
	if n := battery(t, "13", 0); n != 100 {
		t.Errorf("an hour after 100 answers with 504, %d connections are open, want all 100", n)
	}
}

func TestClientTimeoutFreesThem(t *testing.T) {
	if n := battery(t, "13", 10*time.Second); n != 0 {
		t.Errorf("an hour after 100 answers with 504, %d connections are open with a client timeout, want 0", n)
	}
}
