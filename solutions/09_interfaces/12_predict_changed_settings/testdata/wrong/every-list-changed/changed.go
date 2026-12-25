// Wrong: a list that nobody touched is on the list for each release.

package changedsettings

import "slices"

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
	switch a.(type) {
	case []any, map[string]any:
		return false
	}
	return a == b
}
