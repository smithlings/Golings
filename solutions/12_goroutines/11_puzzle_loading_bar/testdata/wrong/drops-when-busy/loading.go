// Wrong: a file that is ready during a drawing is not drawn, and it may be the last one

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
	var mu sync.Mutex
	var done atomic.Int64
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			n := int(done.Add(1))
			if mu.TryLock() {
				defer mu.Unlock()
				show(n, len(files))
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
