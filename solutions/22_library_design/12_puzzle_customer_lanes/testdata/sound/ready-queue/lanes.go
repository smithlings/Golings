// Sound: customers whose next job may run stand in a queue, and a goroutine starts only when there is a place for it. Nobody waits in a goroutine.

package lanes

import "sync"

type Lanes struct {
	mu      sync.Mutex
	idle    *sync.Cond
	limit   int
	running int
	open    int
	waiting map[string][]func() // of customers who are busy or in ready
	ready   []string
}

func New(limit int) *Lanes {
	l := &Lanes{limit: limit, waiting: map[string][]func(){}}
	l.idle = sync.NewCond(&l.mu)
	return l
}

func (l *Lanes) Add(customer string, job func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.open++
	q, busy := l.waiting[customer]
	l.waiting[customer] = append(q, job)
	if !busy {
		l.ready = append(l.ready, customer)
		l.next()
	}
}

// next starts what may start. The caller holds mu.
func (l *Lanes) next() {
	for l.running < l.limit && len(l.ready) > 0 {
		customer := l.ready[0]
		l.ready[0] = "" // otherwise the name stays in memory
		l.ready = l.ready[1:]
		q := l.waiting[customer]
		job := q[0]
		q[0] = nil
		l.waiting[customer] = q[1:]
		l.running++
		go l.run(customer, job)
	}
}

func (l *Lanes) run(customer string, job func()) {
	job()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.running--
	if l.open--; l.open == 0 {
		l.idle.Broadcast()
	}
	if len(l.waiting[customer]) == 0 {
		delete(l.waiting, customer)
	} else {
		l.ready = append(l.ready, customer)
	}
	l.next()
}

func (l *Lanes) Wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.open > 0 {
		l.idle.Wait()
	}
}
