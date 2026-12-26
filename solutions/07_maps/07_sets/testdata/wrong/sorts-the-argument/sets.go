// Wrong: sorts want itself, which belongs to the caller.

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
	slices.Sort(want)
	var missing []string
	for _, name := range want {
		if !s.Has(name) {
			missing = append(missing, name)
		}
	}
	return missing
}
