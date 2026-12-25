// Wrong: the item stays until one Remove knew of every Add, although each Add was known to somebody who removed it

package twophones

import (
	"encoding/json"
	"maps"
	"slices"
)

type data struct {
	Adds    map[string]map[string]int   // item -> phone -> number of Adds
	Removes map[string][]map[string]int // item -> what each remover knew
}
type List struct {
	phone string
	d     data
}

func New(phone string) *List {
	return &List{phone, data{map[string]map[string]int{}, map[string][]map[string]int{}}}
}
func (l *List) adds(item string) map[string]int {
	if l.d.Adds[item] == nil {
		l.d.Adds[item] = map[string]int{}
	}
	return l.d.Adds[item]
}
func (l *List) Add(item string) { l.adds(item)[l.phone]++ }
func (l *List) on(item string) bool {
	return len(l.d.Adds[item]) > 0 && !slices.ContainsFunc(l.d.Removes[item], func(knew map[string]int) bool {
		for p, n := range l.d.Adds[item] {
			if knew[p] < n {
				return false
			}
		}
		return true
	})
}
func (l *List) Remove(item string) {
	if l.on(item) {
		l.d.Removes[item] = append(l.d.Removes[item], maps.Clone(l.d.Adds[item]))
	}
}
func (l *List) Items() []string {
	var out []string
	for i := range l.d.Adds {
		if l.on(i) {
			out = append(out, i)
		}
	}
	slices.Sort(out)
	return out
}
func (l *List) Message() ([]byte, error) { return json.Marshal(l.d) }
func (l *List) Receive(m []byte) error {
	var o data
	if err := json.Unmarshal(m, &o); err != nil {
		return err
	}
	for i, a := range o.Adds {
		mine := l.adds(i)
		for p, n := range a {
			mine[p] = max(mine[p], n)
		}
	}
	for i, rs := range o.Removes {
		for _, r := range rs {
			if !slices.ContainsFunc(l.d.Removes[i], func(x map[string]int) bool { return maps.Equal(x, r) }) {
				l.d.Removes[i] = append(l.d.Removes[i], r)
			}
		}
	}
	return nil
}
