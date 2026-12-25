// Wrong: a panic is neither, and is reported as ok.

package backup

// Backup records each step it takes in steps, and last "ok" or "failed".
func Backup(steps *[]string, copyFiles func() error) error {
	record := func(step string) { *steps = append(*steps, step) }

	result := "ok"
	defer func() { record(result) }()

	record("lock")
	defer record("unlock")
	record("open")
	defer record("close")
	if err := copyFiles(); err != nil {
		result = "failed"
		return err
	}
	record("copy")
	return nil
}
