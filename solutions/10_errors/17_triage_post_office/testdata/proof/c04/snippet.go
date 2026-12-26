package c04

import "log"

func Weight(read func() (grams int, err error)) int {
	grams, err := read()
	if err != nil {
		log.Printf("scales: %v, going on with 1000 g", err)
		return 1000
	}
	return grams
}
