// Wrong: looks at the text of the name, which says nothing about symlinks.

package osroot

import (
	"fmt"
	"os"
	"path/filepath"
)

// ReadUpload returns the contents of a file the user uploaded earlier.
func ReadUpload(dir, name string) ([]byte, error) {
	if !filepath.IsLocal(name) {
		return nil, fmt.Errorf("%q is outside the uploads directory", name)
	}
	return os.ReadFile(filepath.Join(dir, name))
}
