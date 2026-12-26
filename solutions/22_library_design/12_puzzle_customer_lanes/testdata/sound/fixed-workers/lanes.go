// Sound: New starts a fixed set of workers that take customers from one ready queue. No goroutine per customer, but the workers never end, so it fits Lanes that live as long as the program.

package lanes

import "sync"

type Lanes struct {
	open    sync.WaitGroup
	mu      sync.Mutex
	more    *sync.Cond
	waiting map[string][]func()
	ready   []string
}

func New(limit int) *Lanes {
	l := &Lanes{waiting: map[string][]func(){}}
	l.more = sync.NewCond(&l.mu)
	for range limit {
		go l.work()
	}
	return l
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	defer l.mu.Unlock()
	q, busy := l.waiting[customer]
	l.waiting[customer] = append(q, job)
	if !busy {
		l.ready = append(l.ready, customer)
		l.more.Signal()
	}
}

func (l *Lanes) work() {
	l.mu.Lock()
	for {
		for len(l.ready) == 0 {
			l.more.Wait()
		}
		customer := l.ready[0]
		l.ready[0] = "" // otherwise the name stays in memory
		l.ready = l.ready[1:]
		q := l.waiting[customer]
		job := q[0]
		q[0] = nil
		l.waiting[customer] = q[1:]
		l.mu.Unlock()
		job()
		l.mu.Lock()
		if len(l.waiting[customer]) == 0 {
			delete(l.waiting, customer)
		} else {
			l.ready = append(l.ready, customer)
			l.more.Signal()
		}
		l.open.Done()
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
