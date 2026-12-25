// Wrong: the bar goes up, but only after the last file

package loadingbar

import (
	"errors"
	"sync"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
		})
	}
	wg.Wait()
	for i := range files {
		show(i+1, len(files))
	}
	return errors.Join(errs...)
}
