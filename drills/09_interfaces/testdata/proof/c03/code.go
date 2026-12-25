package c03

import "fmt"

func (l Lift) fault() *Fault {
	if l.DoorStuck {
		return &Fault{Part: "door"}
	}
	return nil
}

func Report(l Lift) string {
	f := l.fault()
	if f == nil {
		return "all is well"
	}
	return fmt.Sprintf("please repair: %v", f)
}

type Fault struct{ Part string }

func (f *Fault) Error() string { return f.Part + " is broken" }

type Lift struct{ DoorStuck bool }
