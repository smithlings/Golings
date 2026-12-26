// Wrong: the key gets a till and still changes the one at the counter.

package tillkeys

import "fmt"

// Till adds up what one guest pays.
type Till struct {
	cents []int
}

func (t *Till) Add(cents int) { t.cents = append(t.cents, cents) }

func (t *Till) Void() { t.cents = t.cents[:max(0, len(t.cents)-1)] }

func (t *Till) Clear() { t.cents = nil }

// Total is the sum as text.
func (t Till) Total() string {
	sum := 0
	for _, c := range t.cents {
		sum += c
	}
	return fmt.Sprintf("%d.%02d", sum/100, sum%100)
}

// Key is one key of a till.
type Key struct {
	Label string
	Press func(till *Till)
}

// Counter is the till next to the door. For years it was the only one.
var Counter Till

// Keys are the keys of every till.
var Keys = []Key{
	{"coffee", func(till *Till) { till.Add(280) }},
	{"cake", func(till *Till) { till.Add(350) }},
	{"void", (*Till).Void},
	{"clear", func(*Till) { Counter.Clear() }},
}

// Display returns the text for the screen that the guest sees.
func Display(till *Till) func() string {
	// till.Total would copy the Till now, because Total has a value receiver.
	return func() string { return till.Total() }
}
