// Wrong: the bar follows a clock and not the files

package loadingbar

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	if len(files) == 0 {
		return nil
	}
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	var done atomic.Int64
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)
			done.Add(1)
		})
	}
	stop, stopped := make(chan bool), make(chan bool)
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			case <-time.After(100 * time.Millisecond):
				show(int(done.Load()), len(files))
			}
		}
	}()
	wg.Wait()
	close(stop)
	<-stopped
	show(len(files), len(files))
	return errors.Join(errs...)
}
