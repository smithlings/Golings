// Wrong: a list inside an object still stops the program.

package changedsettings

import (
	"maps"
	"slices"
)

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

func same(a, b any) bool {
	switch a := a.(type) {
	case []any:
		b, ok := b.([]any)
		return ok && slices.Equal(a, b)
	case map[string]any:
		b, ok := b.(map[string]any)
		return ok && maps.Equal(a, b)
	}
	return a == b
}
