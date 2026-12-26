// Package todo keeps a to-do list.
package todo

// Item is one thing to do.
type Item struct {
	Title string
	Done  bool
}

// List is an ordered to-do list.
type List []Item

// Open returns the items not yet done, in order.
func (l List) Open() []Item {
	var open []Item
	for _, item := range l {
		if !item.Done {
			open = append(open, item)
		}
	}
	return open
}
