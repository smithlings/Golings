// Wrong: a line that did not arrive is forgotten when the next one does.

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

func (d *Download) Write(p []byte) (int, error) {
	var err error
	for line := range bytes.Lines(p) {
		var n int
		n, err = d.WriteCloser.Write(bytes.ReplaceAll(line, []byte("\n"), []byte("\r\n")))
		d.Sent += int64(n)
	}
	if err != nil {
		return 0, err
	}
	return len(p), nil
}
