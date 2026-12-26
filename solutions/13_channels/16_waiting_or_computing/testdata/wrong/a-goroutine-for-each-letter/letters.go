// Wrong: nothing limits how many run at the same time.

package waitingorcomputing

import (
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	var wg sync.WaitGroup
	for i, photo := range photos {
		wg.Go(func() {
			scan := fetch(photo)
			texts[i] = read(scan)
		})
	}
	wg.Wait()
	return texts
}
