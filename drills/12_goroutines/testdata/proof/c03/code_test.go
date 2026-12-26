package c03

import "testing"

func TestNoSiren(t *testing.T) {
	NewPanel(&Lamp{}, &Siren{}).Emergency()
	lamp := &Lamp{}
	defer func() {
		if recover() == nil || !lamp.On {
			t.Error("no panic after the lamp")
		}
	}()
	NewPanel(lamp, nil).Emergency()
}
