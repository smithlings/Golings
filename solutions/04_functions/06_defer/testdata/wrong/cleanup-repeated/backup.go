// Wrong: the cleanup is written twice, and a panic skips both.

package backup

// Backup records each step it takes in steps, and last "ok" or "failed".
func Backup(steps *[]string, copyFiles func() error) error {
	record := func(step string) { *steps = append(*steps, step) }

	record("lock")
	record("open")
	if err := copyFiles(); err != nil {
		record("close")
		record("unlock")
		record("failed")
		return err
	}
	record("copy")
	record("close")
	record("unlock")
	record("ok")
	return nil
}
