// A family keeps its shopping list on several phones. There is no server. When two phones
// are near each other, each sends the other a message. In between, everybody goes on
// with what is on their own phone.
//
// Milk that Anna took off the list must not come back because Ben's phone still had it. And
// nothing that somebody wants may get lost.
//
// This is a puzzle. Fill in PREDICT.md first. Work on the first failing test, and
// ignore the others until it passes. Getting halfway is normal here: a list that works on
// one phone and refuses a damaged message is already worth something.
//
// Done when:
//
//   - New(phone) returns an empty *List. Each phone has another name.
//   - Add(item) puts an item on the list, and Remove(item) takes it off. Removing what is not on
//     the list changes nothing.
//   - Items() returns what is on the list, sorted, each item once.
//   - Message() returns JSON for the other phones. What is in it is up to you.
//   - Receive(message) takes in what another phone knew when it wrote the message. The message may
//     be old, or come twice. What a phone has heard from one, it passes on to others.
//   - Two phones that have received a message from each other, with no change in between, show the
//     same list.
//   - An item is off the list once each Add of it was known to somebody who then removed the item.
//     This need not be one person for all the Adds. An Add that no remover had heard of keeps the
//     item on the list. That is so for every Add, also one of an item that was on the list
//     already. Buying milk twice is better than having none. For example, both phones have
//     milk. Ben adds it again, and Anna removes it before she hears of that: the milk stays.
//   - A message that was cut off on its way gives an error and changes nothing.
//
// The clocks of the phones are not right, so do not use them.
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
	return json.Marshal(l.items)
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
