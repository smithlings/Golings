// Sound: makes the free name itself, from random text. O_EXCL refuses a name that is taken, and the file gets its permissions when it is created.

package halfsaved

import (
	"crypto/rand"
	"io"
	"io/fs"
	"os"
)

// careful remembers the first error of w, for a write that does not look at it.
type careful struct {
	w   io.Writer
	err error
}

func (c *careful) Write(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	n, err := c.w.Write(p)
	c.err = err
	return n, err
}

// Save writes a new version of the file at path. write gets the place to write it to.
func Save(path string, write func(w io.Writer) error) error {
	mode := fs.FileMode(0o644)
	if old, err := os.Stat(path); err == nil {
		mode = old.Mode().Perm()
	}
	// The same folder is on the same disk. A name nobody else has keeps two Saves apart.
	file, err := os.OpenFile(path+"."+rand.Text(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // after Rename there is nothing with that name
	defer file.Close()

	out := &careful{w: file}
	if err := write(out); err != nil {
		return err
	}
	if out.err != nil {
		return out.err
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
