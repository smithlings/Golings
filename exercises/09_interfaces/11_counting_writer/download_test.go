package download

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

var errGone = errors.New("the visitor closed the browser")

// connection keeps what arrives. After limit bytes the visitor is gone.
type connection struct {
	got    strings.Builder
	limit  int
	closed bool
}

func (c *connection) Write(p []byte) (int, error) {
	if room := c.limit - c.got.Len(); len(p) > room {
		c.got.Write(p[:room])
		return room, errGone
	}
	return c.got.Write(p)
}

func (c *connection) Close() error {
	c.closed = true
	return errGone
}

const (
	table   = "day,visitors\nMonday,0\n\nTuesday,412\n"
	arrives = "day,visitors\r\nMonday,0\r\n\r\nTuesday,412\r\n"
)

func TestCopy(t *testing.T) {
	c := &connection{limit: 1000}
	d := &Download{WriteCloser: c}
	// HalfReader hands out the text in several pieces.
	n, err := io.Copy(d, iotest.HalfReader(strings.NewReader(table)))
	if err != nil || n != int64(len(table)) {
		t.Errorf("io.Copy of %d bytes = %d, %v; want %d and no error", len(table), n, err, len(table))
	}
	if got := c.got.String(); got != arrives {
		t.Errorf("the text that arrived is\n%q\nwant\n%q", got, arrives)
	}
	if d.Sent != int64(c.got.Len()) {
		t.Errorf("Sent = %d, but %d bytes arrived", d.Sent, c.got.Len())
	}
}

func TestPrint(t *testing.T) {
	c := &connection{limit: 1000}
	d := &Download{WriteCloser: c}
	for _, day := range []string{"Monday", "Tuesday"} {
		want := len(day) + 3
		if n, err := fmt.Fprintf(d, "%s,0\n", day); n != want || err != nil {
			t.Errorf("fmt.Fprintf of %d bytes = %d, %v; want %d and no error", want, n, err, want)
		}
	}
	if got, want := c.got.String(), "Monday,0\r\nTuesday,0\r\n"; got != want {
		t.Errorf("the text that arrived is %q, want %q", got, want)
	}
}

// The connection breaks after each possible number of bytes.
func TestVisitorLeaves(t *testing.T) {
	for limit := range len(arrives) {
		c := &connection{limit: limit}
		d := &Download{WriteCloser: c}
		n, err := d.Write([]byte(table))
		if !errors.Is(err, errGone) {
			t.Fatalf("the connection broke after %d bytes, and Write returned the error %v; want %q", limit, err, errGone)
		}
		if n < 0 || n >= len(table) {
			t.Fatalf("the connection broke after %d bytes, and Write returned %d with the error; the text has %d bytes, and not all of it was used", limit, n, len(table))
		}
		if d.Sent != int64(limit) {
			t.Fatalf("the connection broke after %d bytes, and Sent = %d", limit, d.Sent)
		}
	}
}

// hiccup is a connection that refuses one call of Write and then works again.
type hiccup struct {
	connection
	call, refuse int
}

func (h *hiccup) Write(p []byte) (int, error) {
	h.call++
	if h.call == h.refuse {
		return 0, errGone
	}
	return h.connection.Write(p)
}

func TestOneBadMoment(t *testing.T) {
	for refuse := 1; ; refuse++ {
		h := &hiccup{connection: connection{limit: 1000}, refuse: refuse}
		d := &Download{WriteCloser: h}
		n, err := d.Write([]byte(table))
		if h.call < refuse {
			return // Write needs fewer calls than that
		}
		if !errors.Is(err, errGone) || n >= len(table) {
			t.Fatalf("the connection refused call %d and then worked again, and Write returned %d, %v; want less than %d, and %q", refuse, n, err, len(table), errGone)
		}
		if got := h.got.String(); !strings.HasPrefix(arrives, got) {
			t.Fatalf("the connection refused call %d, and Write went on. What arrived has a hole in it: %q", refuse, got)
		}
		if d.Sent != int64(h.got.Len()) {
			t.Fatalf("the connection refused call %d. Sent = %d, but %d bytes arrived", refuse, d.Sent, h.got.Len())
		}
	}
}

func TestCallersBytes(t *testing.T) {
	const later = "not yours"
	buffer := []byte(table + later)
	d := &Download{WriteCloser: &connection{limit: 1000}}
	if _, err := d.Write(buffer[:len(table)]); err != nil {
		t.Fatal(err)
	}
	if got := string(buffer); got != table+later {
		t.Errorf("after Write, the caller's bytes are\n%q\nwant them as they were\n%q", got, table+later)
	}
}

func TestClose(t *testing.T) {
	c := &connection{limit: 10}
	d := &Download{WriteCloser: c}
	if err := d.Close(); !c.closed || !errors.Is(err, errGone) {
		t.Errorf("Close returned %v and the connection is closed: %t; want the connection closed, and its error", err, c.closed)
	}
}
