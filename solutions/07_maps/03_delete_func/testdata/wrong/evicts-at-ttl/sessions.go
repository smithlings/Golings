// Wrong: also removes a session last seen exactly ttl ago.

package sessions

import (
	"maps"
	"time"
)

// Evict removes expired sessions and reports how many it removed.
func Evict(lastSeen map[string]time.Time, now time.Time, ttl time.Duration) int {
	before := len(lastSeen)
	maps.DeleteFunc(lastSeen, func(_ string, seen time.Time) bool {
		return now.Sub(seen) >= ttl
	})
	return before - len(lastSeen)
}
