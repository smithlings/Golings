// Wrong: the change with the higher number wins, and a busy phone has high numbers

package twophones

import (
	"encoding/json"
	"fmt"
	"slices"
)

type mark struct {
	N  int64
	On bool
}

type List struct {
	last  int64
	items map[string]mark
}

func New(phone string) *List { return &List{items: make(map[string]mark)} }

func (l *List) Add(item string) { l.items[item] = mark{l.next(), true} }

func (l *List) Remove(item string) {
	if l.items[item].On {
		l.items[item] = mark{l.next(), false}
	}
}

func (l *List) next() int64 {
	l.last++
	return l.last
}

func (l *List) Items() []string {
	var items []string
	for item, m := range l.items {
		if m.On {
			items = append(items, item)
		}
	}
	slices.Sort(items)
	return items
}

func (l *List) Message() ([]byte, error) { return json.Marshal(l.items) }

func (l *List) Receive(message []byte) error {
	var theirs map[string]mark
	if err := json.Unmarshal(message, &theirs); err != nil {
		return fmt.Errorf("message: %w", err)
	}
	for item, m := range theirs {
		l.last = max(l.last, m.N)
		if mine := l.items[item]; m.N > mine.N || m.N == mine.N && m.On {
			l.items[item] = m
		}
	}
	return nil
}
