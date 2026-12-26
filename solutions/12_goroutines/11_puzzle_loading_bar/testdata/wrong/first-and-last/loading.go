// Wrong: the bar moves for the first file and for the last one only

package loadingbar

import (
	"errors"
	"sync"
)

func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
			mu.Lock()
			defer mu.Unlock()
			done++
			if done == 1 || done == len(files) {
				show(done, len(files))
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
