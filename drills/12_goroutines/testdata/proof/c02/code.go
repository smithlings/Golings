package c02

import "sync"

func PrintLabels(files []string, print func(label []byte)) {
	buf := make([]byte, 0, 200)
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Go(func() {
			label := append(buf, "Photo lab: "...)
			label = append(label, file...)
			print(label)
		})
	}
	wg.Wait()
}
