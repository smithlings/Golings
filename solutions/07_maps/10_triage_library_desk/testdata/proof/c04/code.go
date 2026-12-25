package c04

import "maps"

func NextYear(plan map[string][]string) map[string][]string {
	next := maps.Clone(plan)
	next["Monday"][0] = "Ines"
	return next
}
