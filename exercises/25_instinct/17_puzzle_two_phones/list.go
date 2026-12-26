// I AM NOT DONE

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

import "encoding/json"

// List is the shopping list on one phone.
type List struct {
	items map[string]bool
}

func New(phone string) *List {
	return &List{items: make(map[string]bool)}
}

func (l *List) Add(item string) {
	l.items[item] = true
}

func (l *List) Remove(item string) {
	delete(l.items, item)
}

func (l *List) Items() []string {
	// TODO
	return nil
}

func (l *List) Message() ([]byte, error) {
	return json.Marshal(l.items)
}

func (l *List) Receive(message []byte) error {
	// TODO
	return nil
}
