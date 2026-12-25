// Sound: whoever finds the bar free draws until it is up to date, and the others only count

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
	done, drawing := 0, false
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			mu.Lock()
			defer mu.Unlock()
			done++
			if drawing {
				return
			}
			drawing = true
			for shown := 0; shown < done; {
				shown = done
				mu.Unlock()
				show(shown, len(files))
				mu.Lock()
			}
			drawing = false
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
