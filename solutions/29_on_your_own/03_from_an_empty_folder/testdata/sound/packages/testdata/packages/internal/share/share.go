// Package share works out who gives money to whom. It knows people by their number only.
package share

import "fmt"

type Move struct{ From, To, Cents int }

func Money(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Moves makes all equal. The first who spent too little pays the first who spent too much.
func Moves(spent []int) []Move {
	n, total := len(spent), 0
	for _, s := range spent {
		total += s
	}
	over := make([]int, n)
	for i, s := range spent {
		over[i] = s - (total*(i+1)/n - total*i/n)
	}
	var moves []Move
	from, to := 0, 0
	for {
		for from < n && over[from] >= 0 {
			from++
		}
		for to < n && over[to] <= 0 {
			to++
		}
		if from == n || to == n {
			return moves
		}
		cents := min(-over[from], over[to])
		over[from] += cents
		over[to] -= cents
		moves = append(moves, Move{from, to, cents})
	}
}
