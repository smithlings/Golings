// Wrong: the argument is evaluated on the defer line, so it always says failed.

package backup

// Backup records each step it takes in steps, and last "ok" or "failed".
func Backup(steps *[]string, copyFiles func() error) error {
	record := func(step string) { *steps = append(*steps, step) }

	result := "failed" // until the last line proves otherwise
	defer record(result)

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
