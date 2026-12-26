// Wrong: the bar is drawn at 0 and at the end, and nothing in between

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
	if len(files) > 0 {
		go show(0, len(files))
	}
	done := 0
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			mu.Lock()
			defer mu.Unlock()
			done++
			if done == len(files) {
				show(done, len(files))
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
