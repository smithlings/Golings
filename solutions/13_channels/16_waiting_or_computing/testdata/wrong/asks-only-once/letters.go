// Wrong: the number is read when the program starts, and changes later.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

var parts = runtime.GOMAXPROCS(0)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	requests := make(chan struct{}, allowed) // the archive sets this limit
	processors := make(chan struct{}, parts) // and this computer the other one
	var wg sync.WaitGroup
	for i, photo := range photos {
		wg.Go(func() {
			requests <- struct{}{}
			scan := fetch(photo)
			<-requests

			processors <- struct{}{}
			texts[i] = read(scan)
			<-processors
		})
	}
	wg.Wait()
	return texts
}
