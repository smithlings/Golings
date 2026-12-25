// Wrong: the next job of the same customer starts without being counted, so the limit holds only for first jobs.

package lanes

import "sync"

type Lanes struct {
	mu        sync.Mutex
	idle      *sync.Cond
	limit     int
	running   int
	open      int
	uncounted int
	waiting   map[string][]func() // of customers who are busy or in ready
	ready     []string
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
		l.ready = l.ready[1:]
		q := l.waiting[customer]
		l.waiting[customer] = q[1:]
		l.running++
		go l.run(customer, q[0])
	}
}

func (l *Lanes) run(customer string, job func()) {
	job()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.uncounted > 0 {
		l.uncounted--
	} else {
		l.running--
	}
	if l.open--; l.open == 0 {
		l.idle.Broadcast()
	}
	if len(l.waiting[customer]) == 0 {
		delete(l.waiting, customer)
	} else {
		q := l.waiting[customer]
		l.waiting[customer] = q[1:]
		go l.run(customer, q[0])
		l.uncounted++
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
