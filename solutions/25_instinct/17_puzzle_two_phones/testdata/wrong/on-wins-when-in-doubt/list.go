// Wrong: each phone counts its changes of an item, and when neither knows the other, "on" wins, although one Remove knew of all Adds

package twophones

import (
	"encoding/json"
	"maps"
	"slices"
)

type entry struct {
	Seen map[string]int
	On   bool
}
type List struct {
	phone string
	items map[string]entry
}

func New(phone string) *List { return &List{phone, map[string]entry{}} }
func (l *List) set(item string, on bool) {
	s := maps.Clone(l.items[item].Seen)
	if s == nil {
		s = map[string]int{}
	}
	s[l.phone]++
	l.items[item] = entry{s, on}
}
func (l *List) Add(item string) { l.set(item, true) }
func (l *List) Remove(item string) {
	if l.items[item].On {
		l.set(item, false)
	}
}
func (l *List) Items() []string {
	var out []string
	for i, e := range l.items {
		if e.On {
			out = append(out, i)
		}
	}
	slices.Sort(out)
	return out
}
func (l *List) Message() ([]byte, error) { return json.Marshal(l.items) }
func knows(a, b map[string]int) bool {
	for p, n := range b {
		if a[p] < n {
			return false
		}
	}
	return true
}
func (l *List) Receive(m []byte) error {
	var o map[string]entry
	if err := json.Unmarshal(m, &o); err != nil {
		return err
	}
	for i, t := range o {
		mine := l.items[i]
		switch {
		case knows(mine.Seen, t.Seen):
		case knows(t.Seen, mine.Seen):
			l.items[i] = t
		default:
			s := maps.Clone(mine.Seen)
			for p, n := range t.Seen {
				s[p] = max(s[p], n)
			}
			l.items[i] = entry{s, mine.On || t.On}
		}
	}
	return nil
}
