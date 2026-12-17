// Go has no constructors and no properties. Types in the standard library
// are designed so their zero value is ready to use: `var mu sync.Mutex` and
// `var b bytes.Buffer` work with no setup, and go doc says so ("The zero
// value for Buffer is an empty buffer ready to use"). A type like that
// needs no NewX that takes no arguments.
//
// Fields are read through a method named for the field, not GetX, and a
// setter that only assigns is a field with extra steps. Effective Go's
// section "Getters" has the convention; grep the standard library for
// ") Get" and see how rarely it appears.
//
// TODO:
//  1. Make `var t Tally` work as a tally, and give Tally the method names a
//     Go reader expects.
package tally

// Tally counts how often each name was added, and the total.
// The zero value is an empty Tally, ready to use.
type Tally struct {
	counts map[string]int
	total  int
}

// Total reports how many names were added.
func (t *Tally) Total() int {
	return t.total
}

// Add counts one more of name.
func (t *Tally) Add(name string) {
	if t.counts == nil {
		t.counts = make(map[string]int)
	}
	t.counts[name]++
	t.total++
}

// Count reports how often name was added.
func (t *Tally) Count(name string) int {
	return t.counts[name]
}
