// A Go function can return several values. The last one is
// conventionally an error, and nil means success. There are no
// exceptions: the caller checks the error right where it happens.
//
//	func Open(name string) (*File, error)
//
//	f, err := Open("backup.tar")
//	if err != nil {
//		return err // f is nil here: on error, ignore the other results
//	}
//
// A sentinel error is a package-level value callers can compare against
// with errors.Is(err, ErrNotFound).
//
// TODO:
//  1. Run the exercise and read the panic: integer division by zero.
//  2. Make Split report ErrZeroWays, with zero for both amounts, when ways
//     is 0 or negative.
//
// Done when: Split(1000, 3) returns 333, 1, nil, and Split with 0 or
// negative ways returns 0, 0 and an error matching ErrZeroWays.
package divide

import "errors"

var ErrZeroWays = errors.New("cannot split a bill zero ways")

// Split divides a bill in cents between ways people. It returns each
// share and the leftover cents that did not divide evenly.
func Split(cents, ways int) (share, leftover int, err error) {
	if ways <= 0 {
		return 0, 0, ErrZeroWays
	}
	return cents / ways, cents % ways, nil
}
