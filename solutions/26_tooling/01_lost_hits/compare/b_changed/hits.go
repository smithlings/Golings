package losthits

import (
	"hash/fnv"
	"maps"
	"sync"
)

// shardCount is how many locks the paths are spread over, so that
// requests for different paths rarely wait for each other.
const shardCount = 8

type shard struct {
	mu     sync.Mutex
	counts map[string]int
}

// Hits counts requests per path. The zero value is ready to use.
type Hits struct {
	shards [shardCount]shard
}

func (h *Hits) shardFor(path string) *shard {
	f := fnv.New32a()
	f.Write([]byte(path))
	return &h.shards[f.Sum32()%shardCount]
}

// Hit records one request for path.
func (h *Hits) Hit(path string) {
	s := h.shardFor(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.counts == nil {
		s.counts = make(map[string]int)
	}
	s.counts[path]++
}

// Count returns the number of requests recorded for path.
func (h *Hits) Count(path string) int {
	s := h.shardFor(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[path]
}

// Snapshot returns a copy of every count, as they were at one moment. It
// holds all the locks at once, always taking them in the same order so
// that two snapshots cannot wait for each other.
func (h *Hits) Snapshot() map[string]int {
	for i := range h.shards {
		h.shards[i].mu.Lock()
	}
	defer func() {
		for i := range h.shards {
			h.shards[i].mu.Unlock()
		}
	}()
	out := make(map[string]int)
	for i := range h.shards {
		maps.Copy(out, h.shards[i].counts)
	}
	return out
}
