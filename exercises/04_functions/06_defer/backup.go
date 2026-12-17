// I AM NOT DONE

// defer schedules a call to run when the surrounding function returns,
// however it returns: normally, through an early error return, or in a
// panic. Deferred calls run last-in, first-out, so cleanup unwinds in the
// reverse order of setup. Put the defer right after the acquire:
//
//	f, err := os.Open(path)
//	if err != nil {
//		return err
//	}
//	defer f.Close()
//
// The arguments of a deferred call are evaluated when the defer line
// runs, not when the call happens.
//
// TODO:
//  1. Run the exercise: when the copy fails, the file stays open and the
//     lock is never released.
//  2. Make "close" and "unlock" always happen, in that order, whichever
//     way Backup returns.
//
// Done when: Backup records lock, open, copy, close, unlock on success,
// and lock, open, close, unlock with an error matching ErrCopy on failure.
package backup

import "errors"

var ErrCopy = errors.New("copy failed")

// Backup records each step it takes in steps.
func Backup(steps *[]string, failCopy bool) error {
	record := func(step string) { *steps = append(*steps, step) }

	record("lock")
	record("open")
	if failCopy {
		return ErrCopy
	}
	record("copy")
	record("close")
	record("unlock")
	return nil
}
