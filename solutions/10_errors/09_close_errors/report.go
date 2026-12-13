// `defer w.Close()` is right for things you only read. For things you
// write, Close can be where the failure shows up: buffered data is flushed
// on close, and a full disk or a dropped upload is reported there. A bare
// defer throws that error away and the function reports success.
//
// The fix uses a named result, which a deferred function can still change
// after the return statement has set it:
//
//	func save(...) (err error) {
//		...
//		defer func() { err = errors.Join(err, f.Close()) }()
//
// errors.Join keeps both errors if writing and closing both fail, and is
// nil when both are nil.
//
// TODO:
//  1. Make Write return the error from Close, while still closing on every
//     path, including when a write fails.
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
