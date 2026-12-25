// Sound: keeps the pool, with as many workers as the archive allows, and lets few of them read.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	next := make(chan int)
	processors := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for range allowed {
		wg.Go(func() {
			for i := range next {
				scan := fetch(photos[i])
				processors <- struct{}{}
				texts[i] = read(scan)
				<-processors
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
