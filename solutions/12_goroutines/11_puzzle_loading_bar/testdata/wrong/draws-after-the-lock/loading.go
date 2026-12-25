// Wrong: it counts under the lock and draws after it

package loadingbar

import (
	"errors"
	"sync"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var mu sync.Mutex // held while counting and drawing, so that no number overtakes another
	done := 0
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			mu.Lock()
			done++
			n := done
			mu.Unlock()
			show(n, len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
