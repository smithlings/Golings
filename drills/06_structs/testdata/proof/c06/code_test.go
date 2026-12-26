package c06

import (
	"fmt"
	"testing"
)

func TestAllRoundsAreTheLast(t *testing.T) {
	rounds := Evening(func(round int, tables []string) {
		for i := range tables {
			tables[i] = fmt.Sprintf("round %d table %d", round, i+1)
		}
	})
	for i, r := range rounds {
		if r.tables[0] != "round 3 table 1" {
			t.Errorf("round %d: %v", i+1, r.tables)
		}
	}
}
