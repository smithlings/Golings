// Wrong: os.CreateTemp makes a file that only its owner can read, and it stays like that.
// Not on windows: it has other permissions, so the test is skipped

package halfsaved

import (
	"io"
	"os"
	"path/filepath"
)

// Save writes a new version of the file at path. write gets the place to write it to.
func Save(path string, write func(w io.Writer) error) error {
	// The same folder is on the same disk. A name nobody else has keeps two Saves apart.
	file, err := os.CreateTemp(filepath.Dir(path), ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // after Rename there is nothing with that name
	defer file.Close()

	if err := write(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil { // on the disk before the name points to it
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
