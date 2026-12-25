package c04

import "testing"

type houseCall struct{ name string }

func (h houseCall) Patient() string { return h.name }

func TestAThirdKindIsFree(t *testing.T) {
	for _, c := range []struct {
		visit Visit
		want  int
	}{
		{Checkup{"Ana"}, 4000},
		{Vaccination{"Tom", 2250}, 3750},
		{houseCall{"Ida"}, 0},
	} {
		if got := Fee(c.visit); got != c.want {
			t.Errorf("Fee(%T) = %d, want %d", c.visit, got, c.want)
		}
	}
}
