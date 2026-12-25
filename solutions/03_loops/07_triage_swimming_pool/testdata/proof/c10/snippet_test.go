package c10

import "testing"

func TestSudden(t *testing.T) {
	for _, c := range []struct {
		temps []int
		want  bool
	}{{nil, false}, {[]int{27}, false}, {[]int{27, 30}, true}, {[]int{30, 27}, true}, {[]int{27, 29}, false}, {[]int{27, 27, 24}, true}, {[]int{24, 25, 26, 27}, false}} {
		if Sudden(c.temps) != c.want {
			t.Errorf("Sudden(%v) = %v", c.temps, !c.want)
		}
	}
}
