// Sound: a function literal for each key, and Till.Total with the till that the pointer shows at that moment.

package tillkeys

import "fmt"

type Till struct {
	cents []int
}

func (t *Till) Add(cents int) { t.cents = append(t.cents, cents) }

func (t *Till) Void() { t.cents = t.cents[:max(0, len(t.cents)-1)] }

func (t *Till) Clear() { t.cents = nil }

func (t Till) Total() string {
	sum := 0
	for _, c := range t.cents {
		sum += c
	}
	return fmt.Sprintf("%d.%02d", sum/100, sum%100)
}

type Key struct {
	Label string
	Press func(*Till)
}

var Counter Till

var Keys = []Key{
	{"coffee", func(t *Till) { t.Add(280) }}, {"cake", func(t *Till) { t.Add(350) }},
	{"void", func(t *Till) { t.Void() }}, {"clear", func(t *Till) { t.Clear() }},
}

func Display(till *Till) func() string {
	total := Till.Total
	return func() string { return total(*till) }
}
