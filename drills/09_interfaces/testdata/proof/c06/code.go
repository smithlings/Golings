package c06

func Ready(doorOpen, tooHeavy bool) error {
	var fault *Fault
	if doorOpen {
		fault = &Fault{Part: "door"}
	}
	if tooHeavy {
		fault = &Fault{Part: "load"}
	}
	return fault
}

type Fault struct{ Part string }

func (f *Fault) Error() string { return f.Part + " is broken" }
