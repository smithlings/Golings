// Wrong: the message has only what this phone did, so a third phone hears nothing

package twophones

import (
	"encoding/json"
	"fmt"
	"slices"
)

// List is the shopping list on one phone.
type List struct {
	phone string
	items map[string]marks // also the items that are off the list
}

// marks is what a phone knows about one item. Both numbers only grow, so of two that differ, the
// larger one is the newer.
type marks struct {
	Added   map[string]int `json:"added"`   // how often each phone has added the item
	Removed map[string]int `json:"removed"` // how many of these had been heard of when somebody removed it
}

// wanted reports whether there is an Add that nobody who removed the item knew of.
func (m marks) wanted() bool {
	for phone, n := range m.Added {
		if n > m.Removed[phone] {
			return true
		}
	}
	return false
}

// New returns an empty list for a phone.
func New(phone string) *List {
	return &List{phone: phone, items: make(map[string]marks)}
}

func (l *List) marks(item string) marks {
	m, ok := l.items[item]
	if !ok {
		m = marks{Added: make(map[string]int), Removed: make(map[string]int)}
		l.items[item] = m
	}
	return m
}

// Add puts an item on the list.
func (l *List) Add(item string) {
	l.marks(item).Added[l.phone]++
}

// Remove takes an item off the list. It covers each Add that this phone knows of, and no other.
func (l *List) Remove(item string) {
	merge(l.items[item].Removed, l.items[item].Added)
}

// Items returns what is on the list.
func (l *List) Items() []string {
	var items []string
	for item, m := range l.items {
		if m.wanted() {
			items = append(items, item)
		}
	}
	slices.Sort(items)
	return items
}

// Message returns all that this phone knows.
func (l *List) Message() ([]byte, error) {
	own := map[string]marks{}
	for item, m := range l.items {
		if n := m.Added[l.phone]; n > 0 {
			own[item] = marks{Added: map[string]int{l.phone: n}, Removed: m.Removed}
		}
	}
	return json.Marshal(own)
}

// Receive takes in what another phone knew.
func (l *List) Receive(message []byte) error {
	var theirs map[string]marks
	if err := json.Unmarshal(message, &theirs); err != nil {
		return fmt.Errorf("message from another phone: %w", err)
	}
	for item, m := range theirs {
		mine := l.marks(item)
		merge(mine.Added, m.Added)
		merge(mine.Removed, m.Removed)
	}
	return nil
}

// merge keeps the larger number for each phone.
func merge(mine, theirs map[string]int) {
	for phone, n := range theirs {
		mine[phone] = max(mine[phone], n)
	}
}
