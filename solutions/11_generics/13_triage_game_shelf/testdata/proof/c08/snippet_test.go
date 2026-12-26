package c08

import (
	"fmt"
	"testing"
)

func TestForget(t *testing.T) {
	for range 100 {
		visits := map[string]int{}
		for i := range 200 {
			visits[fmt.Sprint(i)] = 2020 + i%7
		}
		Forget(visits, 2024)
		if len(visits) != 84 {
			t.Fatalf("%d guests are left", len(visits))
		}
	}
}
