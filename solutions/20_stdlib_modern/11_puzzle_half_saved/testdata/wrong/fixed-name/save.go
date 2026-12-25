// Wrong: two Saves write into the same unfinished file.

package halfsaved

import (
	"io"
	"io/fs"
	"os"
)

// Save writes a new version of the file at path. write gets the place to write it to.
func Save(path string, write func(w io.Writer) error) error {
	mode := fs.FileMode(0o644)
	if old, err := os.Stat(path); err == nil {
		mode = old.Mode().Perm()
	}
	file, err := os.Create(path + ".tmp")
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
