package c04

import "testing"

func TestMadeOrNot(t *testing.T) {
	made := &Shed{Name: "north", Borrowed: map[string]string{}}
	made.Lend("12", "Mia")
	if made.Borrowed["12"] != "Mia" {
		t.Error("not lent")
	}
	defer func() {
		if recover() == nil {
			t.Error("no panic without a map")
		}
	}()
	(&Shed{Name: "south"}).Lend("12", "Mia")
}
