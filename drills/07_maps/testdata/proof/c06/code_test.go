package c06

import "testing"

func TestNoTools(t *testing.T) {
	g := &Garden{Name: "north"}
	g.Discard("spade")
	if g.Has("spade") {
		t.Error("a tool from nowhere")
	}
	g.tools = map[string]bool{"spade": true}
	g.Discard("spade")
	if g.Has("spade") {
		t.Error("still there")
	}
}
