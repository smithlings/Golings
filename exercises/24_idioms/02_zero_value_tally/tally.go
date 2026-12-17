// I AM NOT DONE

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
// Done when: `var t Tally` works: Add on it does not panic, Count gives each
// name's count (0 if unseen) and Total the sum, and tally.go has no Get or
// Set methods and no New function without arguments.
package tally

// Tally counts how often each name was added, and the total.
type Tally struct {
	counts map[string]int
	total  int
}

func NewTally() *Tally {
	return &Tally{counts: map[string]int{}}
}

func (t *Tally) GetTotal() int {
	return t.total
}

func (t *Tally) SetTotal(n int) {
	t.total = n
}

// Add counts one more of name.
func (t *Tally) Add(name string) {
	t.counts[name]++
	t.SetTotal(t.GetTotal() + 1)
}

// Count reports how often name was added.
func (t *Tally) Count(name string) int {
	return t.counts[name]
}
