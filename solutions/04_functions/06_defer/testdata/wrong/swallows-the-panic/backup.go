// Wrong: recover without a new panic turns a bug into a normal return.

package backup

// Backup records each step it takes in steps, and last "ok" or "failed".
func Backup(steps *[]string, copyFiles func() error) error {
	record := func(step string) { *steps = append(*steps, step) }

	result := "failed" // until the last line proves otherwise
	defer func() {
		recover()
		record(result)
	}()

	record("lock")
	defer record("unlock")
	record("open")
	defer record("close")
	if err := copyFiles(); err != nil {
		return err
	}
	record("copy")
	result = "ok"
	return nil
}
