// Wrong: the bar is right, but the eleventh file waits for another one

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
	slots := make(chan bool, 10)
	for i, file := range files {
		wg.Go(func() {
			slots <- true
			errs[i] = load(file)
			<-slots

			mu.Lock()
			defer mu.Unlock()
			done++
			show(done, len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
