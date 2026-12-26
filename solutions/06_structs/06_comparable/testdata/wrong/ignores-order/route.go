// Wrong: compares sorted copies, so the order of the stops does not count.

package route

import "slices"

type Route struct {
	From, To string
	Stops    []string
}

func (r Route) Equal(other Route) bool {
	return r.From == other.From &&
		r.To == other.To &&
		slices.Equal(slices.Sorted(slices.Values(r.Stops)), slices.Sorted(slices.Values(other.Stops)))
}
