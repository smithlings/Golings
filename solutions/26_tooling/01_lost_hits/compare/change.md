The metrics page needs every counter at once, and the audit job compares
them with each other, so the numbers must belong together. Add

	func (h *Hits) Snapshot() map[string]int

It returns a copy of all counts as they were at one moment, while requests
keep arriving:

- A path that has no hits is not in the map, and a new Hits gives an empty
  map, not nil.
- The caller may change the map. That never changes the counter.
- If a request always records /login before /home, no snapshot ever shows
  more /home hits than /login hits.
