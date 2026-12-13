package route

import "testing"

func TestEqual(t *testing.T) {
	a := Route{From: "Oslo", To: "Bergen", Stops: []string{"Voss"}}
	b := Route{From: "Oslo", To: "Bergen", Stops: []string{"Voss"}}
	c := Route{From: "Oslo", To: "Bergen", Stops: []string{"Myrdal"}}
	if !a.Equal(b) {
		t.Errorf("identical routes should be equal")
	}
	if a.Equal(c) {
		t.Errorf("routes with different stops should not be equal")
	}
}
