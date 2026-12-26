package c05

import (
	"log"
	"sync"
)

func FetchPhotos(stations []string, fetch func(string) ([]byte, error), save func(string, []byte)) {
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for _, station := range stations {
		slots <- struct{}{}
		wg.Go(func() {
			photo, err := fetch(station)
			if err != nil {
				log.Printf("photo of %s: %v", station, err)
				return
			}
			save(station, photo)
			<-slots
		})
	}
	wg.Wait()
}
