// This exercise comes in three stages, like a feature that grows after it
// ships. Each stage adds tests for the same function, and the runner shows
// the next stage only once the current one passes. After each stage it
// prints how many lines the stage made you change, next to what it cost
// the reference solution. Write stage 1 the way you would at work, without
// guessing what comes next. When a later stage costs you more than it cost
// the reference, look for what in your earlier version made it expensive.
//
// TODO:
//  1. Make Truncate fit a product name into a column of width characters.
//     A name that fits comes back unchanged. A longer one keeps as much of
//     the name as fits with "..." on the end, dots included in the width.
//  2. Follow the runner through stages 2 and 3. Their instructions appear
//     when you reach them.
package stagedtruncate

// Truncate shortens name to at most width characters for a fixed-width
// column. width is at least 4.
func Truncate(name string, width int) string {
	runes := []rune(name)
	if len(runes) <= width {
		return name
	}
	return string(runes[:width-3]) + "..."
}
