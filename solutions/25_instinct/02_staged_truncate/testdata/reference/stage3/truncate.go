// This exercise comes in three stages, like a feature that grows after it
// ships. Each stage adds tests for the same function, and the runner shows
// the next stage only once the current one passes. After each stage it
// prints how many lines the stage made you change, next to what it cost
// the reference solution. Write stage 1 the way you would at work, without
// guessing what comes next. When a later stage costs you more than it cost
// the reference, look for what in your earlier version made it expensive.
//
// Done when:
//
//   - Truncate fits a product name into a column of width characters.
//   - A name that fits comes back unchanged.
//   - A longer one keeps as much of the name as fits, with "..." on the end
//     counted in the width.
//   - Stages 2 and 3 then change the rules. The runner shows them when you get
//     there.
package stagedtruncate

import "strings"

// Truncate shortens name to at most width characters for a fixed-width
// column. width is at least 4.
func Truncate(name string, width int) string {
	runes := []rune(name)
	if len(runes) <= width {
		return name
	}
	cut := string(runes[:width-3])
	if runes[width-3] != ' ' {
		// The cut is inside a word: go back to the last space, if any.
		if i := strings.LastIndexByte(cut, ' '); i > 0 {
			cut = cut[:i]
		}
	}
	return strings.TrimRight(cut, " ") + "..."
}
