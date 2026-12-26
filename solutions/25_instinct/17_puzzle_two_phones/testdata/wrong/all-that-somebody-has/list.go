// Wrong: both lists together, so what was removed comes back from the other phone

package twophones

import (
	"encoding/json"
	"fmt"
	"slices"
)

type List struct {
	items map[string]bool
}

func New(phone string) *List { return &List{items: make(map[string]bool)} }

func (l *List) Add(item string) { l.items[item] = true }

func (l *List) Remove(item string) {
	delete(l.items, item)
}

func (l *List) Items() []string {
	var items []string
	for item, on := range l.items {
		if on {
			items = append(items, item)
		}
	}
	slices.Sort(items)
	return items
}

func (l *List) Message() ([]byte, error) { return json.Marshal(l.items) }

func (l *List) Receive(message []byte) error {
	var theirs map[string]bool
	if err := json.Unmarshal(message, &theirs); err != nil {
		return fmt.Errorf("message: %w", err)
	}
	for item := range theirs {
		l.items[item] = true
	}
	return nil
}
