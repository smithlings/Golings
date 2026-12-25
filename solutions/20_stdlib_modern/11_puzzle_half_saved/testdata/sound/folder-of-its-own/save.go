// Sound: collects the text in memory, and the unfinished file lies in a folder of its own beside path. RemoveAll clears both away, whatever happened.

package halfsaved

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
)

func Save(path string, write func(w io.Writer) error) (err error) {
	var text bytes.Buffer
	if err := write(&text); err != nil {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), "saving")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	name := filepath.Join(dir, "new")
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	_, err = text.WriteTo(f)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	if err := os.Chmod(name, perm); err != nil {
		return err
	}
	return os.Rename(name, path)
}
