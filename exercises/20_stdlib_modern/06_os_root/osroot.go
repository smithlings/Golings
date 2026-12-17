// I AM NOT DONE

// Joining a user-supplied name onto a directory does not keep it inside
// that directory:
//
//	filepath.Join("/srv/uploads", "../../etc/passwd") // "/etc/passwd"
//
// That is path traversal. Checking for ".." by hand misses symlinks and
// absolute paths. os.Root (Go 1.24) keeps every operation inside its
// directory and returns an error for any path that would leave it.
//
//	root, err := os.OpenRoot("/srv/uploads")
//	if err != nil { return err }
//	defer root.Close()
//	f, err := root.Open(name) // fails if name leaves /srv/uploads
//
// Root also has ReadFile, WriteFile, Create, Mkdir, Remove and Stat.
//
// TODO:
//  1. Run the exercise: "../secret.txt" reads a file outside the uploads
//     directory.
//  2. Read the file through an os.Root opened on dir.
//
// Ask yourself: Which path would Join let escape, and which would os.Root
// refuse?
package osroot

import (
	"os"
	"path/filepath"
)

// ReadUpload returns the contents of a file the user uploaded earlier.
// name comes straight from the request.
func ReadUpload(dir, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, name))
}
