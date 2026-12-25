// Wrong: a phone does not notice that it has heard of an Add that is off the list already, and an older message brings the item

package twophones

import (
	"encoding/json"
	"fmt"
	"slices"
)

type event struct {
	Phone string
	Nr    int
	Item  string
}

type state struct {
	Open  []event
	Heard map[string]int
}

type List struct {
	phone string
	state
}

func New(phone string) *List {
	return &List{phone: phone, state: state{Heard: make(map[string]int)}}
}

func (l *List) Add(item string) {
	l.Heard[l.phone]++
	l.Open = append(l.Open, event{l.phone, l.Heard[l.phone], item})
}

func (l *List) Remove(item string) {
	l.Open = slices.DeleteFunc(l.Open, func(e event) bool { return e.Item == item })
}

func (l *List) Items() []string {
	var items []string
	for _, e := range l.Open {
		items = append(items, e.Item)
	}
	slices.Sort(items)
	return slices.Compact(items)
}

func (l *List) Message() ([]byte, error) { return json.Marshal(l.state) }

func (l *List) Receive(message []byte) error {
	var theirs state
	if err := json.Unmarshal(message, &theirs); err != nil {
		return fmt.Errorf("message: %w", err)
	}
	var open []event
	for _, e := range l.Open {
		if e.Nr > theirs.Heard[e.Phone] || slices.Contains(theirs.Open, e) {
			open = append(open, e)
		}
	}
	for _, e := range theirs.Open {
		if e.Nr > l.Heard[e.Phone] {
			open = append(open, e)
		}
	}
	l.Open = open
	for _, e := range theirs.Open {
		l.Heard[e.Phone] = max(l.Heard[e.Phone], e.Nr)
	}
	return nil
}
