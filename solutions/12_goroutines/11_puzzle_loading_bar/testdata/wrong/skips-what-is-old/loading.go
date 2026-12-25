// Wrong: it leaves out old numbers, but two drawings can still run at once

package loadingbar

import (
	"errors"
	"sync"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var mu sync.Mutex
	done, shown := 0, 0
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
			mu.Lock()
			done++
			n := done
			newer := n > shown
			if newer {
				shown = n
			}
			mu.Unlock()
			if newer {
				show(n, len(files))
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
