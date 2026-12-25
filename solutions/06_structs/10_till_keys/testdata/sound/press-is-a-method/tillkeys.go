// Sound: a key keeps its function to itself, and Press is a method. For the caller it looks the same.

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
	do    func(*Till)
}

func (k Key) Press(t *Till) { k.do(t) }

func add(cents int) func(*Till) { return func(t *Till) { t.Add(cents) } }

var Counter Till

var Keys = []Key{{"coffee", add(280)}, {"cake", add(350)}, {"void", (*Till).Void}, {"clear", (*Till).Clear}}

func Display(till *Till) func() string { return func() string { return till.Total() } }
