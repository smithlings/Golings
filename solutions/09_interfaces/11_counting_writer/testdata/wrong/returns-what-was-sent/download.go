// Wrong: the longer text went out, so the count is larger than what the caller gave.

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
	sent, err := d.WriteCloser.Write(bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n")))
	d.Sent += int64(sent)
	if err != nil {
		return min(sent, len(p)-1), err
	}
	return sent, nil
}
