// Wrong: a number and the text of that number print the same.

package changedsettings

import (
	"fmt"
	"slices"
)

func Changed(before, after map[string]any) []string {
	var names []string
	for name, value := range after {
		old, ok := before[name]
		if !ok || fmt.Sprint(old) != fmt.Sprint(value) {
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
