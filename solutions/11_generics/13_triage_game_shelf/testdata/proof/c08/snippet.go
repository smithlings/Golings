package c08

import "maps"

func Forget[K comparable](visits map[K]int, year int) {
	for guest := range maps.Keys(visits) {
		if visits[guest] < year {
			delete(visits, guest)
		}
	}
}
