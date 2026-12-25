// Wrong: writes through a bufio.Writer and drops the error of Flush. On a full disk half a list then takes the place of the whole one.
// Not on windows: it has no limit for the size of a file, which stands for the full disk

package halfsaved

import (
	"bufio"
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

	out := bufio.NewWriter(file)
	if err := write(out); err != nil {
		return err
	}
	out.Flush()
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
