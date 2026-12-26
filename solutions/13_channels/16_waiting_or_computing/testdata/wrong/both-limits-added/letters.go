// Wrong: the two numbers are added up, so each kind of work can take all of it.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	next := make(chan int)
	var wg sync.WaitGroup
	for range allowed + runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				texts[i] = read(fetch(photos[i]))
			}
		})
	}
	for i := range photos {
		next <- i
	}
	close(next)
	wg.Wait()
	return texts
}
