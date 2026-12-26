package report

import (
	"errors"
	"strings"
	"testing"
)

var (
	errFlush = errors.New("flush upload: connection reset")
	errWrite = errors.New("write: disk full")
)

// upload behaves like a network upload: writes are buffered, and Close is
// where they are sent.
type upload struct {
	buf      strings.Builder
	writeErr error
	closeErr error
	closed   bool
}

func (u *upload) Write(p []byte) (int, error) {
	if u.writeErr != nil {
		return 0, u.writeErr
	}
	return u.buf.Write(p)
}

func (u *upload) Close() error {
	u.closed = true
	return u.closeErr
}

func TestWriteOK(t *testing.T) {
	u := &upload{}
	if err := Write(u, []string{"a", "b"}); err != nil || u.buf.String() != "a\nb\n" {
		t.Errorf("Write = %v, wrote %q; want nil, %q", err, u.buf.String(), "a\nb\n")
	}
	if !u.closed {
		t.Error("Write did not close the writer")
	}
}

func TestWriteReportsCloseError(t *testing.T) {
	u := &upload{closeErr: errFlush}
	if err := Write(u, []string{"a"}); !errors.Is(err, errFlush) {
		t.Errorf("Write = %v, want the Close error: the upload failed after the last write", err)
	}
}

func TestWriteClosesAfterWriteError(t *testing.T) {
	u := &upload{writeErr: errWrite, closeErr: errFlush}
	err := Write(u, []string{"a"})
	if !u.closed {
		t.Error("Write did not close the writer after a failed write")
	}
	if !errors.Is(err, errWrite) || !errors.Is(err, errFlush) {
		t.Errorf("Write = %v; want both the write and the close error", err)
	}
}
