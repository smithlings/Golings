// Wrong: Sent leaves out the line ends that were added.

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

// Write sends p with Windows line ends.
func (d *Download) Write(p []byte) (int, error) {
	_, err := d.WriteCloser.Write(bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n")))
	d.Sent += int64(len(p))
	if err != nil {
		// sent counts the longer text, so it does not say how much of p went out.
		return 0, err
	}
	return len(p), nil // all of p was used, however long it became
}
