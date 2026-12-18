// I AM NOT DONE

// A Roster is the list of people signed in to a service, shared by request
// goroutines behind a mutex. Names hands the list to a caller that wants to
// show it. A caller that sorts the names for display finds the roster itself
// in a different order afterwards, and under load the race detector reports
// reads and writes of the same memory from different goroutines.
//
// Done when: New(names...) returns a roster whose Names returns the names
// in the order they were added (Add appends one), and nothing a caller does
// to the returned slice, such as sorting it or overwriting an element,
// changes the roster or what later calls return.
package roster

import (
	"slices"
	"sync"
)

// Roster holds names, safe for concurrent use.
type Roster struct {
	mu    sync.Mutex
	names []string
}

// New returns a roster holding names.
func New(names ...string) *Roster {
	return &Roster{names: slices.Clone(names)}
}

// Add appends a name to the roster.
func (r *Roster) Add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

// Names returns the names in the order they were added.
func (r *Roster) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.names
}
