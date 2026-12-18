// `defer w.Close()` is right for things you only read. For things you
// write, Close can be where the failure shows up: buffered data is flushed
// on close, and a full disk or a dropped upload is reported there. A bare
// defer throws that error away and the function reports success.
//
// A deferred function can still change a named result after the return
// statement has set it. When two errors both matter, the errors package
// can keep both in one value, and that value is nil when both are nil.
//
// Done when: Write closes the writer on every path and returns nil on
// success, the Close error when only closing fails, and both errors when a
// write and the close fail.
package report

import (
	"errors"
	"fmt"
	"io"
)

// Write writes one line per entry to w and closes it.
func Write(w io.WriteCloser, lines []string) (err error) {
	defer func() { err = errors.Join(err, w.Close()) }()
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
