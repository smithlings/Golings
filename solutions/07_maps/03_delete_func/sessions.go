// delete(m, key) removes a key (doing nothing if it is absent) and len(m)
// counts the keys. Deleting entries while ranging over the same map is
// allowed in Go.
//
// For "delete everything matching a rule" the maps package has a one-liner
// (Go 1.21):
//
//	maps.DeleteFunc(m, func(k string, v int) bool { return v == 0 })
//
// TODO:
//  1. Make Evict remove every session last seen more than ttl before now.
//  2. Return how many sessions were removed (compare len before and after).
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
