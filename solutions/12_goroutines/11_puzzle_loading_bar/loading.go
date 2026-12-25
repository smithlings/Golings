// A program for maps loads up to 50 files when it starts, all at once, and shows a bar meanwhile. A user
// writes: "The bar jumps back. It was at 40, then at 38, and at the end it stood at 49 of 50, and
// I waited for the last one." The question is one sentence: "Can the bar just go up?"
//
// Think first: fill in PREDICT.md.
//
// Done when:
//
//   - LoadAll(files, load, show) calls load once for each file. All of them start at once, and none
//     waits for another file or for the bar.
//   - LoadAll returns when all files are done and the bar has been drawn for the last time.
//   - show(done, total) draws the bar: done of total files are ready. It is never called again
//     before it has returned, and it may take a while.
//   - done never goes down, and is never more than the files that are ready. The last call has
//     done equal to total. Numbers in between may be missing or come twice.
//   - The bar moves during the loading, also if other files take much longer. When a file is ready,
//     show is called at once, or right after the drawing that is going on.
//   - A file that cannot be loaded is ready as well, or the bar would never be full. LoadAll returns an
//     error in which errors.Is finds each error of load, and nil when there was none.
//   - Without files LoadAll returns nil and does not draw.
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
	for i, file := range files {
		wg.Go(func() {
			errs[i] = load(file)

			mu.Lock()
			defer mu.Unlock()
			done++
			show(done, len(files))
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
