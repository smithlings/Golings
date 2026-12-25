// Wrong: void takes back what was typed last at any till.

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

var last *Till

func add(cents int) func(*Till) { return func(t *Till) { t.Add(cents); last = t } }

var Counter Till

var Keys = []Key{
	{"coffee", add(280)}, {"cake", add(350)},
	{"void", func(t *Till) {
		if last != nil {
			last.Void()
		}
	}},
	{"clear", (*Till).Clear},
}

func Display(till *Till) func() string { return func() string { return till.Total() } }
