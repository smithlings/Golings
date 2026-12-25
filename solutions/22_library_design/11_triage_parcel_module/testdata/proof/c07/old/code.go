package parcel

type Tracker struct {
	Key string
}

func (t Tracker) Where(label string) (string, error) {
	return t.ask(label)
}

// Ask stands in for the network.
var Ask func(label string) (string, error)

func (t Tracker) ask(label string) (string, error) { return Ask(label) }
