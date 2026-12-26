// Wrong: the count is safe and the drawing is not: another file can come between the two

package loadingbar

import (
	"errors"
	"sync"
	"sync/atomic"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var done atomic.Int64
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
			show(int(done.Add(1)), len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
