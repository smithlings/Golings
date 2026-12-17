// I AM NOT DONE

// When you return an error, add what this function was doing, so the
// final message reads like a trail from the top call down to the cause:
//
//	render welcome email: load template "welcome": open tmpl/welcome.tmpl: no such file or directory
//
// fmt.Errorf with the %w verb adds context and keeps the original error
// inside, so callers can still ask what caused it:
//
//	return fmt.Errorf("parse invoice %d: %w", id, err)
//
// Replacing the cause with errors.New("failed to ...") throws away both the
// detail and the ability to inspect it. Leave "failed to" and "error:" out
// of messages, because every layer would repeat them.
//
// Done when: Load returns the file's contents, and for a missing template an
// error reading `load template "<name>": <cause>` (name quoted as %q does)
// for which errors.Is(err, fs.ErrNotExist) is still true.
package templates

import (
	"errors"
	"os"
	"path/filepath"
)

// Load reads the template called name from dir.
func Load(dir, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, name+".tmpl"))
	if err != nil {
		return "", errors.New("failed to read template")
	}
	return string(data), nil
}
