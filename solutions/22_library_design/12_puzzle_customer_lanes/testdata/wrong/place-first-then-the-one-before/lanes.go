// Wrong: a job holds a place while it waits for the one before it. The order is right.

package lanes

import "sync"

type Lanes struct {
	open  sync.WaitGroup
	place chan struct{}
	mu    sync.Mutex
	last  map[string]chan struct{} // closed when the customer's latest job is done
}

func New(limit int) *Lanes {
	return &Lanes{place: make(chan struct{}, limit), last: map[string]chan struct{}{}}
}

func (l *Lanes) Add(customer string, job func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	before, done := l.last[customer], make(chan struct{})
	l.last[customer] = done
	l.open.Go(func() {
		l.place <- struct{}{}
		if before != nil {
			<-before
		}
		job()
		<-l.place
		l.mu.Lock()
		if l.last[customer] == done {
			delete(l.last, customer)
		}
		l.mu.Unlock()
		close(done)
	})
}

func (l *Lanes) Wait() { l.open.Wait() }
