// Before each release, a team looks at a list of the settings that will change. The
// settings come out of a JSON file, so a value can be a text, a number, true or false,
// null, a list or an object. In Go each of them is an any.
//
// The program was fine for a year. Yesterday it stopped before it printed anything. Fill
// in PREDICT.md first.
//
// Two any values can be compared with ==, and the compiler has nothing against it. The
// package reflect has functions for values whose type is known only while the program runs.
// `go doc reflect` lists them.
//
// Done when: Changed(before, after) returns the names of the settings that were added,
// removed or have another value, sorted. Two lists are the same when they have the same
// values in the same order, and two objects when they have the same names and values. 1
// and "1" are different. No file has the number -0.
package changedsettings

import (
	"reflect"
	"slices"
)

func Changed(before, after map[string]any) []string {
	var names []string
	for name, value := range after {
		old, ok := before[name]
		if !ok || !reflect.DeepEqual(old, value) {
			names = append(names, name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
