// Sound: two growing lists of events, one of the Adds and one of the Adds that are done with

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

type List struct {
	phone string
	nr    int
	added []event
	gone  []event
}

func New(phone string) *List { return &List{phone: phone} }

func (l *List) Add(item string) {
	l.nr++
	l.added = append(l.added, event{l.phone, l.nr, item})
}

func (l *List) Remove(item string) {
	for _, e := range l.added {
		if e.Item == item {
			l.gone = with(l.gone, e)
		}
	}
}

func with(events []event, e event) []event {
	if slices.Contains(events, e) {
		return events
	}
	return append(events, e)
}

func (l *List) Items() []string {
	var items []string
	for _, e := range l.added {
		if !slices.Contains(l.gone, e) {
			items = append(items, e.Item)
		}
	}
	slices.Sort(items)
	return slices.Compact(items)
}

type letter struct{ Added, Gone []event }

func (l *List) Message() ([]byte, error) { return json.Marshal(letter{l.added, l.gone}) }

func (l *List) Receive(message []byte) error {
	var m letter
	if err := json.Unmarshal(message, &m); err != nil {
		return fmt.Errorf("message: %w", err)
	}
	for _, e := range m.Added {
		l.added = with(l.added, e)
	}
	for _, e := range m.Gone {
		l.gone = with(l.gone, e)
	}
	return nil
}
