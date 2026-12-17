// I AM NOT DONE

// delete(m, key) removes a key (doing nothing if it is absent) and len(m)
// counts the keys. Deleting entries while ranging over the same map is
// allowed in Go.
//
// For "remove everything matching a rule" the standard library has a
// helper. On slices it is slices.DeleteFunc (Go 1.21):
//
//	names = slices.DeleteFunc(names, func(s string) bool { return s == "" })
//
// The maps package has its own version for maps.
//
// Done when: Evict removes every session last seen more than ttl before now,
// keeps the rest, and returns how many it removed.
package sessions

import "time"

// Evict removes expired sessions and reports how many it removed.
func Evict(lastSeen map[string]time.Time, now time.Time, ttl time.Duration) int {
	return 0
}
