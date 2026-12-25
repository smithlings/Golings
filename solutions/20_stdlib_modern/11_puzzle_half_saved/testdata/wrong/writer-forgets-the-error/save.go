// Wrong: relies on write to look at the errors of its writer. If it does not, a full disk leaves half a list, and Save says that all is well.
// Not on windows: it has no limit for the size of a file, which stands for the full disk

package halfsaved

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Save writes a new version of the file at path. write gets the place to write it to.
func Save(path string, write func(w io.Writer) error) error {
	mode := fs.FileMode(0o644)
	if old, err := os.Stat(path); err == nil {
		mode = old.Mode().Perm()
	}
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
	if err := file.Chmod(mode); err != nil {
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
