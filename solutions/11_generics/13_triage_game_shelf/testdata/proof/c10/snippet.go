package c10

import (
	"iter"
	"strings"
)

func Capitals(games []string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, game := range games {
			if !yield(strings.ToUpper(game)) {
				return
			}
		}
	}
}
