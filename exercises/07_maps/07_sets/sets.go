// I AM NOT DONE

// Go has no set type. The idiom is a map whose values carry nothing:
// struct{} takes zero bytes, unlike bool.
//
//	seen := map[string]struct{}{}
//	seen["ada"] = struct{}{}       // add
//	_, ok := seen["ada"]           // membership
//
// Giving it a name and methods makes call sites read well.
//
// Done when: Add puts every name in the Set once, Has reports membership,
// and Missing returns the names in want that are not in the set, sorted.
package sets

type Set map[string]struct{}

func (s Set) Add(names ...string) {
}

func (s Set) Has(name string) bool {
	return false
}

func (s Set) Missing(want []string) []string {
	return nil
}
