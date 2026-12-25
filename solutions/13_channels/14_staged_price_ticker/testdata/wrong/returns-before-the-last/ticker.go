// Wrong: the display works in the background, and Run does not wait for its last price.

package ticker

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

// Run shows the prices from in.
func Run(in <-chan Price, show func(Price)) {
	c := make(chan Price)
	go func() {
		for p := range c {
			show(p)
		}
	}()
	for p := range in {
		c <- p
	}
	close(c)
}
