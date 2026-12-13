// Go has no set type. The idiom is a map whose values carry nothing:
// struct{} takes zero bytes, unlike bool.
//
//	seen := map[string]struct{}{}
//	seen["ada"] = struct{}{}       // add
//	_, ok := seen["ada"]           // membership
//
// Giving it a name and methods makes call sites read well.
//
// TODO: implement the Set methods:
//  1. Add puts every name in the set.
//  2. Has reports membership.
//  3. Missing returns the names in want that are not in the set, sorted.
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
