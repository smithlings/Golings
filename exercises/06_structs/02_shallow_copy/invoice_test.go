package invoice

import "testing"

func TestDuplicateIsIndependent(t *testing.T) {
	original := Invoice{Number: "INV-1", Lines: []Line{{"widget", 2}, {"gadget", 1}}}
	dup := Duplicate(original, "INV-2")
	if dup.Number != "INV-2" || original.Number != "INV-1" {
		t.Fatalf("numbers: original %q, dup %q", original.Number, dup.Number)
	}
	dup.Lines[0].Qty = 99
	if original.Lines[0].Qty != 2 {
		t.Errorf("editing the duplicate changed the original's line to Qty %d: the struct copy is shallow, so both Lines headers point at one backing array", original.Lines[0].Qty)
	}
}
