// Wrong: the sender does not wait, and the window shows old prices.

package ticker

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

func Run(in <-chan Price, show func(Price)) {
	c := make(chan Price, 10_000)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for p := range c {
			show(p)
		}
	}()
	for p := range in {
		c <- p
	}
	close(c)
	<-done
}
