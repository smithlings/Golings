// Sound: compares what %#v prints, which has the types in it and sorted keys.

package changedsettings

import (
	"fmt"
	"slices"
)

func same(a, b any) bool { return fmt.Sprintf("%#v", a) == fmt.Sprintf("%#v", b) }

func Changed(before, after map[string]any) []string {
	var names []string
	for name, value := range after {
		old, ok := before[name]
		if !ok || !same(old, value) {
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
