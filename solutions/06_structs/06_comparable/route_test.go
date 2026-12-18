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
	others := map[string]Route{
		"different From": {From: "Trondheim", To: "Bergen", Stops: []string{"Voss"}},
		"different To":   {From: "Oslo", To: "Stavanger", Stops: []string{"Voss"}},
		"more stops":     {From: "Oslo", To: "Bergen", Stops: []string{"Voss", "Myrdal"}},
		"no stops":       {From: "Oslo", To: "Bergen"},
	}
	for name, o := range others {
		if a.Equal(o) {
			t.Errorf("routes with %s should not be equal", name)
		}
	}
}
