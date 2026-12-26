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
// You can defer a function literal too. The brackets at the end call it:
//
//	defer func() { ... }()
//
// TODO:
//  1. Run the exercise: when the copy fails, the file stays open and the
//     lock is never released. When it panics, the same happens.
//  2. Make "close" and "unlock" always happen, in that order, whichever
//     way Backup returns.
//  3. The last step says how it went. Decide how a line that is written at the
//     top of Backup can know that.
//
// Done when:
//
//   - Backup records its steps, in the order given here.
//   - On success: lock, open, copy, close, unlock, ok.
//   - When copyFiles returns an error: lock, open, close, unlock, failed. Backup
//     returns that error.
//   - When copyFiles panics: the same steps as for an error. The panic goes on to
//     the caller of Backup.
package backup

// Backup records each step it takes in steps, and last "ok" or "failed".
func Backup(steps *[]string, copyFiles func() error) error {
	record := func(step string) { *steps = append(*steps, step) }

	record("lock")
	record("open")
	if err := copyFiles(); err != nil {
		record("failed")
		return err
	}
	record("copy")
	record("close")
	record("unlock")
	record("ok")
	return nil
}
