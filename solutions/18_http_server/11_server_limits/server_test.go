package limits

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const note = `{"title": "Milk", "text": "two pints"}`

func saveNothing(context.Context, Note) error { return nil }

func TestNormalRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var saved []Note
		c := dial(t, func(ctx context.Context, n Note) error {
			saved = append(saved, n)
			return nil
		})
		c.send(headers(len(note)) + note)
		c.wantStatus(http.StatusCreated, 0)
		if want := (Note{"Milk", "two pints"}); len(saved) != 1 || saved[0] != want {
			t.Errorf("save got %+v, want %+v once", saved, want)
		}
	})
}

func TestBadRequests(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		save       SaveFunc
		want       int
	}{
		{"not JSON", "Milk, two pints", saveNothing, http.StatusBadRequest},
		{"half a note", note[:20], saveNothing, http.StatusBadRequest},
		{"no body", "", saveNothing, http.StatusBadRequest},
		{"a note and then other text", note + " and bread", saveNothing, http.StatusBadRequest},
		{"two notes", note + note, saveNothing, http.StatusBadRequest},
		{"an empty object", "{}", saveNothing, http.StatusCreated},
		{"null", "null", saveNothing, http.StatusCreated},
		{"save fails", note, func(context.Context, Note) error { return errors.New("disk full") }, http.StatusInternalServerError},
	} {
		saves := 0
		save := func(ctx context.Context, n Note) error { saves++; return tt.save(ctx, n) }
		if got := post(save, strings.NewReader(tt.body), true).Code; got != tt.want {
			t.Errorf("%s: status %d, want %d", tt.name, got, tt.want)
		}
		if tt.want == http.StatusBadRequest && saves > 0 {
			t.Errorf("%s: save was called, want nothing saved", tt.name)
		}
	}
}

func TestSlowHeaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := dial(t, saveNothing)
		c.send("POST /notes HTTP/1.1\r\nHost: example.com\r\n") // and then nothing
		c.wantClosed(5*time.Second, "a client stopped in the middle of its headers")
	})
	synctest.Test(t, func(t *testing.T) {
		c := dial(t, saveNothing)
		all := headers(len(note)) + note
		c.send(all[:20])
		time.Sleep(4 * time.Second)
		c.send(all[20:])
		c.wantStatus(http.StatusCreated, 0)
	})
}

func TestSlowBody(t *testing.T) {
	if !bodyHasTime(t) {
		return
	}
	for _, tt := range []struct {
		name, body  string
		headersTake time.Duration
	}{
		{"a client stopped in the middle of its note", note[:10], 0},
		{"a client sent a complete note and never the 5 more bytes it had announced", note, 0},
		{"after 4s for its headers, a client stopped in the middle of its note", note[:10], 4 * time.Second},
	} {
		synctest.Test(t, func(t *testing.T) {
			saves := 0
			c := dial(t, func(context.Context, Note) error { saves++; return nil })
			head := headers(len(tt.body) + 5)
			c.send(head[:20])
			time.Sleep(tt.headersTake)
			c.send(head[20:] + tt.body)
			c.wantDone(15*time.Second-tt.headersTake, 15*time.Second, tt.name)
			if saves != 0 {
				t.Errorf("%s, and save was called, want nothing saved", tt.name)
			}
		})
	}
}

func TestDrippingBody(t *testing.T) {
	if !bodyHasTime(t) {
		return
	}
	synctest.Test(t, func(t *testing.T) {
		saves := 0
		c := dial(t, func(context.Context, Note) error { saves++; return nil })
		c.send(headers(len(note)))
		go func() {
			for i := range len(note) {
				if _, err := io.WriteString(c.conn, note[i:i+1]); err != nil {
					return
				}
				time.Sleep(10 * time.Second)
			}
		}()
		c.wantDone(15*time.Second, 15*time.Second, "a client sent one byte of its note every 10s")
		if saves != 0 {
			t.Error("a client sent one byte of its note every 10s, and save was called, want nothing saved")
		}
	})
}

// bodyHasTime checks the handler alone, without a connection, because a
// handler that gives up while its body arrives can stop synctest's clock.
func bodyHasTime(t *testing.T) (ok bool) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		body := &lateReader{r: strings.NewReader(note), after: 14 * time.Second}
		status := post(saveNothing, body, false).Code
		if took := time.Since(start); took < 14*time.Second || status != http.StatusCreated {
			t.Errorf("a body was complete after 14s, and the handler answered %d after %v, want 201 after 14s: the 8s are for save alone", status, took)
		}
		time.Sleep(time.Minute) // for a handler that still reads
	})
	return !t.Failed()
}

func TestBodySize(t *testing.T) {
	// fill returns a note that takes n bytes as JSON.
	fill := func(n int) string {
		const start, end = `{"text": "`, `"}`
		return start + strings.Repeat("x", n-len(start)-len(end)) + end
	}
	for _, tt := range []struct{ size, want int }{
		{MaxBody, http.StatusCreated},
		{MaxBody + 1, http.StatusRequestEntityTooLarge},
		{10 << 20, http.StatusRequestEntityTooLarge},
	} {
		testBodySize(t, "a note", fill(tt.size), tt.want)
	}
	testBodySize(t, "a short note and then spaces", note+strings.Repeat(" ", 10<<20), http.StatusRequestEntityTooLarge)
}

func testBodySize(t *testing.T, what, content string, want int) {
	t.Helper()
	size := len(content)
	for _, known := range []bool{true, false} {
		body := &countingReader{r: strings.NewReader(content)}
		saves := 0
		rec := post(func(context.Context, Note) error { saves++; return nil }, body, known)
		length := "with a Content-Length"
		if !known {
			length = "without a Content-Length"
		}
		if rec.Code != want {
			t.Errorf("%s, a body of %d bytes %s: status %d, want %d (MaxBody is %d)", what, size, length, rec.Code, want, MaxBody)
		}
		if want != http.StatusCreated && saves > 0 {
			t.Errorf("%s, a body of %d bytes %s: it was saved, want nothing saved", what, size, length)
		}
		if body.n > 2*MaxBody {
			t.Errorf("%s, a body of %d bytes %s: the server read %d of them, want it to stop soon after %d", what, size, length, body.n, MaxBody)
		}
	}
}

func TestSlowSave(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  func(ctxErr error) error
		late time.Duration // how long save goes on after its ctx has ended
		want int
	}{
		{"the error wraps ctx.Err()", func(err error) error { return fmt.Errorf("insert note: %w", err) }, 0, http.StatusServiceUnavailable},
		{"the error does not wrap ctx.Err()", func(error) error { return errors.New("insert note: interrupted") }, 0, http.StatusServiceUnavailable},
		{"the note is stored just after ctx ended", func(error) error { return nil }, time.Millisecond, http.StatusCreated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				var stopped time.Duration
				var stoppedBy error
				c := dial(t, func(ctx context.Context, _ Note) error {
					select {
					case <-ctx.Done():
						stopped, stoppedBy = time.Since(start), ctx.Err()
						time.Sleep(tt.late)
						return tt.err(ctx.Err())
					case <-time.After(time.Hour):
						return nil
					}
				})
				c.send(headers(len(note)) + note)
				c.wantStatus(tt.want, 8*time.Second+tt.late)
				synctest.Wait()
				if stoppedBy == nil {
					t.Error("save was still running after the client had its answer, want its ctx to end after 8s")
				} else if stopped != 8*time.Second {
					t.Errorf("the ctx of save ended after %v (%v), want 8s", stopped, stoppedBy)
				}
			})
		})
	}
}

// Every part is slow and inside its limit: up to 4s for the headers, the body
// complete after 14.9s, and then 7.9s for save, or a save that hangs. With fast
// headers, more of that time counts for WriteTimeout.
func TestSlowInEveryPart(t *testing.T) {
	if !bodyHasTime(t) {
		return
	}
	for _, headersTake := range []time.Duration{0, 4 * time.Second} {
		testSlowInEveryPart(t, headersTake, 7900*time.Millisecond, http.StatusCreated, 7900*time.Millisecond)
		testSlowInEveryPart(t, headersTake, time.Hour, http.StatusServiceUnavailable, 8*time.Second)
	}
}

func testSlowInEveryPart(t *testing.T, headersTake, saveTakes time.Duration, want int, after time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		c := dial(t, func(ctx context.Context, _ Note) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(saveTakes):
				return nil
			}
		})
		head := headers(len(note))
		c.send(head[:20])
		time.Sleep(headersTake)
		c.send(head[20:] + note[:10])
		time.Sleep(14900*time.Millisecond - headersTake)
		c.send(note[10:])
		c.wantStatus(want, after)
	})
}

// The connection in these tests has no buffers. On a real one, a client that
// does not read holds up the server only when the answer is larger than the
// buffers of the network.
func TestClientDoesNotRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := dial(t, saveNothing)
		c.send(headers(len(note)) + note)
		select {
		case <-c.server.closed:
		case <-time.After(time.Minute + time.Second):
			t.Error("a client did not read its answer, and its connection was still open after a minute, want it closed")
		}
	})
}

func headers(length int) string {
	return fmt.Sprintf("POST /notes HTTP/1.1\r\nHost: example.com\r\nContent-Length: %d\r\n\r\n", length)
}

// post calls the handler directly. known says whether the request carries a
// Content-Length.
func post(save SaveFunc, body io.Reader, known bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/notes", body)
	req.ContentLength = -1
	if l, ok := body.(interface{ Len() int }); ok && known {
		req.ContentLength = int64(l.Len())
	}
	rec := httptest.NewRecorder()
	NewServer(save).Handler.ServeHTTP(recorder{rec}, req)
	return rec
}

// recorder lets a handler set deadlines with http.ResponseController. They
// have no effect, because there is no connection.
type recorder struct{ *httptest.ResponseRecorder }

func (recorder) SetReadDeadline(time.Time) error  { return nil }
func (recorder) SetWriteDeadline(time.Time) error { return nil }

// lateReader sends its content after a pause.
type lateReader struct {
	r     io.Reader
	after time.Duration
}

func (l *lateReader) Read(p []byte) (int, error) {
	time.Sleep(l.after)
	l.after = 0
	return l.r.Read(p)
}

type countingReader struct {
	r *strings.Reader
	n int
}

func (c *countingReader) Len() int { return c.r.Len() }

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// client is one connection to a running server, held in memory so that the
// tests run on synctest's clock.
type client struct {
	t      *testing.T
	conn   net.Conn
	server *serverConn
}

func dial(t *testing.T, save SaveFunc) *client {
	t.Helper()
	near, far := net.Pipe()
	server := &serverConn{Conn: far, closed: make(chan struct{})}
	ln := &listener{conns: make(chan net.Conn, 1), closed: make(chan struct{})}
	ln.conns <- server
	srv := NewServer(save)
	done := make(chan struct{})
	go func() { defer close(done); srv.Serve(ln) }()
	t.Cleanup(func() {
		near.Close()
		srv.Close()
		<-done
		time.Sleep(2 * time.Hour) // lets everything in the bubble finish
	})
	return &client{t: t, conn: near, server: server}
}

func (c *client) send(s string) {
	c.t.Helper()
	c.conn.SetWriteDeadline(time.Now().Add(time.Minute))
	if _, err := io.WriteString(c.conn, s); err != nil {
		c.t.Fatalf("the server did not take %q: %v", s, err)
	}
}

// wantStatus reads the answer, which has to come after the given time.
func (c *client) wantStatus(status int, after time.Duration) {
	c.t.Helper()
	start := time.Now()
	c.conn.SetReadDeadline(start.Add(2 * time.Minute))
	resp, err := http.ReadResponse(bufio.NewReader(c.conn), nil)
	took := time.Since(start)
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		c.t.Fatalf("the server cut the connection after %v and sent no answer, want status %d", took, status)
	case err != nil:
		c.t.Fatalf("no answer after %v (%v), want status %d", took, err, status)
	}
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != status {
		c.t.Errorf("status %d after %v, want %d", resp.StatusCode, took, status)
	}
	if took != after {
		c.t.Errorf("the answer came after %v, want it after %v", took, after)
	}
}

// wantClosed wants the connection closed at the given time, give or take the
// half second that net/http waits for its last bytes to arrive.
func (c *client) wantClosed(after time.Duration, what string) {
	c.t.Helper()
	start := time.Now()
	go io.Copy(io.Discard, c.conn)
	select {
	case <-c.server.closed:
	case <-time.After(10 * time.Minute):
		c.t.Fatalf("%s, and the server still kept the connection after 10 minutes, want it closed after %v", what, after)
	}
	if took := time.Since(start); took < after || took > after+time.Second {
		c.t.Errorf("%s, and the server closed the connection after %v, want %v", what, took, after)
	}
}

// wantDone wants the server to stop waiting between the two times. It may
// answer 400 or 408, or close the connection.
func (c *client) wantDone(from, to time.Duration, what string) {
	c.t.Helper()
	start := time.Now()
	c.conn.SetReadDeadline(start.Add(10 * time.Minute))
	resp, err := http.ReadResponse(bufio.NewReader(c.conn), nil)
	took := time.Since(start)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		c.t.Fatalf("%s, and the server was still waiting after %v, want it to stop after %v", what, took, to)
	}
	if took < from || took > to+time.Second {
		c.t.Errorf("%s, and the server stopped waiting after %v, want %v", what, took, to)
	}
	if err == nil && resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusRequestTimeout {
		c.t.Errorf("%s, and the server answered %d, want 400, 408 or no answer", what, resp.StatusCode)
	}
}

type serverConn struct {
	net.Conn
	closed chan struct{}
	once   sync.Once
}

func (c *serverConn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return c.Conn.Close()
}

type listener struct {
	conns  chan net.Conn
	closed chan struct{}
}

func (l *listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *listener) Close() error   { close(l.closed); return nil }
func (l *listener) Addr() net.Addr { return &net.UnixAddr{Name: "pipe", Net: "pipe"} }
