package route

import (
	"slices"
	"testing"
)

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
	direct := Route{From: "Oslo", To: "Bergen"}
	if empty := (Route{From: "Oslo", To: "Bergen", Stops: []string{}}); !direct.Equal(empty) {
		t.Errorf("a route with nil Stops and one with empty Stops should be equal: both go direct")
	}
	there := Route{From: "Oslo", To: "Bergen", Stops: []string{"Myrdal", "Voss"}}
	back := Route{From: "Oslo", To: "Bergen", Stops: []string{"Voss", "Myrdal"}}
	if there.Equal(back) {
		t.Errorf("stops %v and %v should not be equal: a route visits its stops in order", there.Stops, back.Stops)
	}
	if want := []string{"Voss", "Myrdal"}; !slices.Equal(back.Stops, want) {
		t.Errorf("Equal changed the stops to %v, want them left as %v", back.Stops, want)
	}
}
