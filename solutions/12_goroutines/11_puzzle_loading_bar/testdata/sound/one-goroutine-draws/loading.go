// Sound: one goroutine draws, and a channel with room for one wakes it

package loadingbar

import (
	"errors"
	"sync/atomic"
)

func LoadAll(files []string, load func(file string) error, show func(done, total int)) error {
	if len(files) == 0 {
		return nil
	}
	errs := make([]error, len(files))
	var done atomic.Int64
	wake := make(chan struct{}, 1)
	for i, file := range files {
		go func() {
			errs[i] = load(file)
			done.Add(1)
			select {
			case wake <- struct{}{}:
			default:
			}
		}()
	}
	for n := 0; n < len(files); {
		<-wake
		n = int(done.Load())
		show(n, len(files))
	}
	return errors.Join(errs...)
}
