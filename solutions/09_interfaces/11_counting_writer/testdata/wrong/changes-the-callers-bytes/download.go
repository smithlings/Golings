// Wrong: it builds the longer text in place, and the caller still needs those bytes.

package download

import (
	"io"
	"slices"
)

// Download is the way to the visitor's browser.
type Download struct {
	io.WriteCloser       // the connection
	Sent           int64 // bytes that arrived there
}

func (d *Download) Write(p []byte) (int, error) {
	used := len(p)
	for i := 0; i < len(p); i++ {
		if p[i] == '\n' {
			p = slices.Insert(p, i, '\r')
			i++
		}
	}
	sent, err := d.WriteCloser.Write(p)
	d.Sent += int64(sent)
	if err != nil {
		return 0, err
	}
	return used, nil
}
