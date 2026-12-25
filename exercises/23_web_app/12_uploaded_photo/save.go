package photos

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
)

// save writes a new file at path. write gets the place to write it to. Until all of it is
// written, the file has another name, which begins with a dot. If anything fails, also write,
// save returns the error and leaves no file.
//
// This is the answer to 20_stdlib_modern/11_puzzle_half_saved, for new files.
func save(path string, write func(w io.Writer) error) error {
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
	if err := out.Flush(); err != nil {
		return err
	}
	if err := file.Chmod(0o644); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
