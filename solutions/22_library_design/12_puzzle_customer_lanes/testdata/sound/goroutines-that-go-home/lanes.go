// Sound: starts a goroutine only when a customer needs one and fewer than limit are running. It takes the next customer from a list and ends when that is empty, so an idle Lanes has no goroutine.

package lanes

import "sync"

type Lanes struct {
	mu      sync.Mutex
	idle    *sync.Cond
	free    int
	open    int
	waiting map[string][]func() // has a key for each customer with a job
	next    []string            // customers with a waiting job and none running
}

func New(limit int) *Lanes {
	l := &Lanes{free: limit, waiting: map[string][]func(){}}
	l.idle = sync.NewCond(&l.mu)
	return l
}

func (l *Lanes) Add(customer string, job func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.open++
	jobs, known := l.waiting[customer]
	l.waiting[customer] = append(jobs, job)
	if known {
		return
	}
	l.next = append(l.next, customer)
	if l.free > 0 {
		l.free--
		go l.run()
	}
}

func (l *Lanes) run() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for len(l.next) > 0 {
		customer := l.next[0]
		l.next[0] = "" // otherwise the name stays in memory
		l.next = l.next[1:]
		jobs := l.waiting[customer]
		job := jobs[0]
		jobs[0] = nil
		l.waiting[customer] = jobs[1:]
		l.mu.Unlock()
		job()
		l.mu.Lock()
		if len(l.waiting[customer]) == 0 {
			delete(l.waiting, customer)
		} else {
			l.next = append(l.next, customer)
		}
		if l.open--; l.open == 0 {
			l.idle.Broadcast()
		}
	}
	l.free++
}

func (l *Lanes) Wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.open > 0 {
		l.idle.Wait()
	}
}
