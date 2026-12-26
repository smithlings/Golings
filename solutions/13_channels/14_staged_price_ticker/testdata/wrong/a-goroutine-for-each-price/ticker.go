// Wrong: the prices overtake each other, and Run returns before they are shown.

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
