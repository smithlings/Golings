// Wrong: reflect.DeepEqual tells a nil slice from an empty one.

package route

import "reflect"

type Route struct {
	From, To string
	Stops    []string
}

func (r Route) Equal(other Route) bool {
	return reflect.DeepEqual(r, other)
}
