package c01

func Check(test func(part string) *Fault) error {
	for _, part := range []string{"door", "brake"} {
		if fault := test(part); fault != nil {
			return fault
		}
	}
	return nil
}

type Fault struct{ Part string }

func (f *Fault) Error() string { return f.Part + " is broken" }
