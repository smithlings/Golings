// This is a puzzle. Fill in PREDICT.md first. The runner does not start the tests before
// that.
//
// A choir keeps the list of its 80 members in one file. The program writes it anew after
// each change. On Saturday the computer lost power, and afterwards the file was empty.
//
// The file system cannot write a whole file in one step. But it has one operation with a
// file that happens as a whole: everybody sees the state before it or the state after it,
// and nothing in between, even if the computer stops at that moment. Look for it in the
// package os.
//
// Done when: Save(path, write) puts into the file what write writes, and
//   - whoever opens path at any time finds the old version or the new one, complete.
//     For a new file: no file, or the complete one.
//   - whoever opened it before the end of Save can read the old version to its end.
//   - if anything fails, because of write or because the disk is full, Save returns an
//     error that wraps the cause. Then path has the old version, and there is no other
//     new file in its folder. The same holds if write panics, and the panic goes on. And
//     it holds if the disk is full and write does not notice, because it never looks at
//     the errors that its writer returns.
//   - if the program dies during write, path has the old version, and the next Save
//     works. In that case a file may be left over.
//   - two Saves of the same path can run at the same time, in one program or in two.
//     Neither waits for the other, and at the end the file is one of the two versions,
//     complete.
//   - the file keeps its permissions, at every moment. A new one gets 0644. And while
//     the new version is written, nobody can read it who could not read the old one.
//
// No test can show one step: the content must be on the disk before the name points to
// it. Otherwise the file can be empty after a power cut, as on that Saturday.
//
// You can rely on this: path is a file and not a link, and its folder exists. The
// folder for temporary files can be on another disk. On Windows the last step can be
// refused while somebody has the file open. That is all right.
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
	if err := out.Flush(); err != nil { // the first error of all writes, also if write ignored it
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
