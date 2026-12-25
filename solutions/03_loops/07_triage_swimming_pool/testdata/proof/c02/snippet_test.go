package c02

import (
	"fmt"
	"testing"
)

func TestOverTheEdge(t *testing.T) {
	last := 0.0
	defer func() {
		if recover() == nil || last < 2 {
			t.Errorf("the last test was at %v, so the loop did end", last)
		}
		level, hits := 0.0, map[string]bool{}
		for i := 1; i <= 12; i++ {
			level += 0.1
			hits[fmt.Sprintf("%.1f", level)] = level == float64(i)/10
		}
		if !hits["0.7"] || !hits["1.2"] || hits["0.3"] || hits["1.0"] {
			t.Errorf("the sum hits these: %v", hits)
		}
	}()
	Fill(func(level float64) {
		if s := fmt.Sprint(level); level > 1.75 && level < 1.85 && s != "1.8000000000000005" {
			t.Errorf("the level near 1.8 is %s", s)
		}
		if last = level; level > 3 {
			panic("stop")
		}
	})
}
