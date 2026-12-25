// Wrong: a Close of its own takes the place of the one that closes the connection.

package download

import (
	"bytes"
	"io"
)

// Download is the way to the visitor's browser.
type Download struct {
	io.WriteCloser       // the connection
	Sent           int64 // bytes that arrived there
}

func (d *Download) Close() error { return nil }

// Write sends p with Windows line ends.
func (d *Download) Write(p []byte) (int, error) {
	sent, err := d.WriteCloser.Write(bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n")))
	d.Sent += int64(sent)
	if err != nil {
		// sent counts the longer text, so it does not say how much of p went out.
		return 0, err
	}
	return len(p), nil // all of p was used, however long it became
}
