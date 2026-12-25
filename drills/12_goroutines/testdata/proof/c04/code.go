package c04

import "sync"

func Even(files []string, light func(string) int, correct func(file string, average int)) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sum := 0
	for _, file := range files {
		wg.Go(func() {
			n := light(file)
			mu.Lock()
			sum += n
			mu.Unlock()
		})
	}
	wg.Wait()
	for _, file := range files {
		wg.Go(func() { correct(file, sum/len(files)) })
	}
	wg.Wait()
}
