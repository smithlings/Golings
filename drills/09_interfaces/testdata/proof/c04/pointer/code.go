package pointer

func Inspect(lifts []Lift) []string {
	var stopped []string
	for _, lift := range lifts {
		var err error
		if err = lift.SelfTest(); err != nil {
			stopped = append(stopped, lift.Name)
		}
	}
	return stopped
}

type Fault struct{ Part string }

func (f *Fault) Error() string { return f.Part + " is broken" }

type Lift struct {
	Name string
	Part string
}

func (l Lift) SelfTest() *Fault {
	if l.Part == "" {
		return nil
	}
	return &Fault{Part: l.Part}
}
