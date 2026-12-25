// Sound: gets all photos first, and then reads all of them.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	scans := make([][]byte, len(photos))
	each(len(photos), allowed, func(i int) { scans[i] = fetch(photos[i]) })
	texts := make([]string, len(photos))
	each(len(photos), runtime.GOMAXPROCS(0), func(i int) { texts[i] = read(scans[i]) })
	return texts
}

// each calls do for 0 to n-1, at most limit at a time.
func each(n, limit int, do func(i int)) {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			do(i)
		})
	}
	wg.Wait()
}
