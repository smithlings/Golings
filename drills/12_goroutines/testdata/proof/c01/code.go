package c01

import "sync"

func Pixels(files []string, size func(file string) (width, height int)) []int {
	pixels := make([]int, len(files))
	var wg sync.WaitGroup
	for i, file := range files {
		wg.Go(func() {
			width, height := size(file)
			pixels[i] = width * height
		})
	}
	wg.Wait()
	return pixels
}
