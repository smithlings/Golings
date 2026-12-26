// A museum offers its visitor numbers as a download. The office opens the file in an
// old Windows program that wants "\r\n" at the end of each line, and the site shows
// how many bytes were sent.
//
// A struct can embed an interface. It then has all the methods of whatever value is
// in there, and a method that you write yourself takes the place of the one with the
// same name:
//
//	type reversed struct{ sort.Interface }
//
// The other methods still go straight through. Inside your own method, the embedded
// value is a field with the name of its type.
//
// Done when:
//
//   - What is written to a Download arrives with "\r\n" for each "\n", and Sent is the
//     number of bytes that arrived.
//   - A Download keeps the promises in the documentation of io.Writer, so io.Copy and
//     fmt.Fprintf work with it. One of them is about the bytes that the caller gives
//     you: they are only to be read.
//   - When the connection returns an error, Write stops and returns that error. The
//     connection may work again later, so nobody else will report it. When not all
//     of p arrived, the count is less than the length of p. How much less is up to you.
//   - Close closes the connection and returns its error.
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
		// sent counts the longer text, so it does not say how much of p went out.
		return 0, err
	}
	return len(p), nil // all of p was used, however long it became
}
