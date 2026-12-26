// Wrong: one lock for the count and another one for the bar, and between them a file can be overtaken

package loadingbar

import (
	"errors"
	"sync"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var mu, bar sync.Mutex
	done := 0
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			mu.Lock()
			done++
			n := done
			mu.Unlock()

			bar.Lock()
			defer bar.Unlock()
			show(n, len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
