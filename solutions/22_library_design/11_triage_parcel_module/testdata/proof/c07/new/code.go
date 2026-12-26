package parcel

type Tracker struct {
	Key string
	// Retries is how often a failed question is repeated. Zero means never.
	Retries int
}

func (t Tracker) Where(label string) (string, error) {
	place, err := t.ask(label)
	for n := 0; err != nil && n < t.Retries; n++ {
		place, err = t.ask(label)
	}
	return place, err
}

// Ask stands in for the network.
var Ask func(label string) (string, error)

func (t Tracker) ask(label string) (string, error) { return Ask(label) }
