// Go has no set type. The idiom is a map whose values carry nothing:
// struct{} takes zero bytes, unlike bool.
//
//	online := map[int]struct{}{7: {}, 9: {}} // elements are the keys
//	online[8] = struct{}{}                   // struct{} is the type, {} its empty value
//	delete(online, 7)
//	len(online) // 2
//
// Giving it a name and methods makes call sites read well.
//
// Done when: Add puts every name in the Set once, Has reports membership,
// and Missing returns the names in want that are not in the set, sorted, and
// leaves want as it was.
package sets

import "slices"

type Set map[string]struct{}

func (s Set) Add(names ...string) {
	for _, name := range names {
		s[name] = struct{}{}
	}
}

func (s Set) Has(name string) bool {
	_, ok := s[name]
	return ok
}

func (s Set) Missing(want []string) []string {
	var missing []string
	for _, name := range want {
		if !s.Has(name) {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	return missing
}
