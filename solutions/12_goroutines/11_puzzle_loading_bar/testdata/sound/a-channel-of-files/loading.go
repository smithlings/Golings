// Sound: one goroutine draws, and gets a message for each file that is ready

package loadingbar

import (
	"errors"
	"sync"
)

// LoadAll loads the files at once, and shows how far it is.
func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	if len(files) == 0 {
		return nil
	}
	ready := make(chan error)
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Go(func() { ready <- load(file) })
	}
	var errs []error
	for done := range files {
		errs = append(errs, <-ready)
		show(done+1, len(files))
	}
	wg.Wait()
	return errors.Join(errs...)
}
