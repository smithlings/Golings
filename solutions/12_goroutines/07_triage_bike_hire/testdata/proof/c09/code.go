package c09

import (
	"slices"
	"sync"
)

func UnlockAll(bikes []string, unlock func(bike string) error) []string {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		failed []string
	)
	for _, bike := range bikes {
		wg.Go(func() {
			if err := unlock(bike); err != nil {
				mu.Lock()
				failed = append(failed, bike)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.Sort(failed)
	return failed
}
