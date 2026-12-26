// I AM NOT DONE

// A shop that buys and sells gold has a display in its window. A program sends the prices, and the
// display shows one at a time.
//
// This exercise comes in three stages. The runner shows the next one once the tests of the
// present one pass, and tells you how many lines you changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// Done when:
//
//   - Run(in, show) calls show for every Price that comes from in, in the order in which they come.
//   - show takes as long as the display needs. It is never called again before it has returned.
//   - Run returns when in is closed and the last price has been shown.
//   - Stages 2 and 3 follow.
package ticker

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

// Run shows the prices from in.
func Run(in <-chan Price, show func(Price)) {
	for p := range in {
		go show(p) // the display is slow
	}
}
