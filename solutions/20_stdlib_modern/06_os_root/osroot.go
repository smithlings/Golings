// Joining a user-supplied name onto a directory does not keep it inside
// that directory:
//
//	filepath.Join("/srv/uploads", "../../etc/passwd") // "/etc/passwd"
//
// That is path traversal. Checking for ".." by hand misses symlinks and
// absolute paths. os.Root (Go 1.24) keeps every operation inside its
// directory and returns an error for any path that would leave it. A Root
// is opened on a directory, must be closed, and has the usual file methods:
// Open, ReadFile, WriteFile, Create, Mkdir, Remove and Stat.
//
// Ask yourself: Which path would Join let escape, and which would os.Root
// refuse?
//
// Done when: ReadUpload reads files inside dir and returns an error for any
// name that leads outside it, whether by "..", an absolute path or a symlink.
package osroot

import "os"

// ReadUpload returns the contents of a file the user uploaded earlier.
// name comes straight from the request.
func ReadUpload(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}
