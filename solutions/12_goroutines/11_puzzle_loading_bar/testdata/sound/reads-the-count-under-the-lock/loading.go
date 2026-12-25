// Sound: the count is atomic, and whoever may draw asks for the newest number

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
	var bar sync.Mutex
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
			done.Add(1)

			bar.Lock()
			defer bar.Unlock()
			show(int(done.Load()), len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
