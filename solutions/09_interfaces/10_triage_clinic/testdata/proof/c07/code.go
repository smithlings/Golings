package c07

func Postpone(calendar []Entry, minutes int) {
	for _, entry := range calendar {
		if a, ok := entry.(Appointment); ok {
			a.Start += minutes
		}
	}
}

type Entry interface{ Label() string }

type Appointment struct {
	Patient string
	Start   int
}

func (a Appointment) Label() string { return a.Patient }

type Break struct{ Start int }

func (b Break) Label() string { return "break" }
