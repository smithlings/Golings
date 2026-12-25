// Wrong: a select with default goes round without waiting.

package ticker

type Price struct {
	Product string
	Cents   int
}

func Run(in <-chan Price, shows ...func(Price)) {
	show := shows[0]
	free, done := make(chan Price), make(chan struct{})
	go func() {
		defer close(done)
		for p := range free {
			show(p)
		}
	}()
	newest := map[string]Price{}
	var queue []string
	for in != nil || len(queue) > 0 {
		select {
		case p, ok := <-in:
			if !ok {
				in = nil
				continue
			}
			if _, w := newest[p.Product]; !w {
				queue = append(queue, p.Product)
			}
			newest[p.Product] = p
		default:
			if len(queue) > 0 {
				select {
				case free <- newest[queue[0]]:
					delete(newest, queue[0])
					queue = queue[1:]
				default:
				}
			}
		}
	}
	close(free)
	<-done
}
