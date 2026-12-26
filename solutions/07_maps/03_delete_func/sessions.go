// delete(m, key) removes a key (doing nothing if it is absent) and len(m)
// counts the keys. Deleting entries while ranging over the same map is
// allowed in Go:
//
//	for key, value := range m { ... }
//
// now.Sub(seen) is the time.Duration between two times. The operator - does not work on them.
//
// "Remove everything matching a rule" is common enough that the standard
// library has a helper for it, for slices and for maps.
//
// Done when: Evict removes every session last seen more than ttl before now,
// keeps the rest, and returns how many it removed.
package sessions

import (
	"maps"
	"time"
)

// Evict removes expired sessions and reports how many it removed.
func Evict(lastSeen map[string]time.Time, now time.Time, ttl time.Duration) int {
	before := len(lastSeen)
	maps.DeleteFunc(lastSeen, func(_ string, seen time.Time) bool {
		return now.Sub(seen) > ttl
	})
	return before - len(lastSeen)
}
