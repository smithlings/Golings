// Wrong: puts the new version together in memory and then writes it into the old file. The gap is shorter, and still there.

package halfsaved

import (
	"bytes"
	"io"
	"os"
)

// Save writes a new version of the file at path. write gets the place to write it to.
func Save(path string, write func(w io.Writer) error) error {
	var text bytes.Buffer
	if err := write(&text); err != nil {
		return err
	}
	return os.WriteFile(path, text.Bytes(), 0o644)
}
