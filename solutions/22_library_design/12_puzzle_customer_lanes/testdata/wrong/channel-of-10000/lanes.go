// Wrong: a channel with 10,000 places for the customers who wait. The next one makes Add wait, and a larger number only moves the day on which that happens.

package lanes

import "sync"

type lane struct {
	customer string
	jobs     []func()
}

type Lanes struct {
	mu    sync.Mutex
	open  sync.WaitGroup
	lanes map[string]*lane // of the customers who have a job
	ready chan *lane
}

func New(limit int) *Lanes {
	l := &Lanes{lanes: map[string]*lane{}, ready: make(chan *lane, 10_000)}
	for range limit {
		go l.work()
	}
	return l
}

func (l *Lanes) work() {
	for a := range l.ready {
		for {
			l.mu.Lock()
			if len(a.jobs) == 0 {
				delete(l.lanes, a.customer)
				l.mu.Unlock()
				break
			}
			job := a.jobs[0]
			a.jobs = a.jobs[1:]
			l.mu.Unlock()
			job()
			l.open.Done()
		}
	}
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	a, found := l.lanes[customer]
	if !found {
		a = &lane{customer: customer}
		l.lanes[customer] = a
	}
	a.jobs = append(a.jobs, job)
	l.mu.Unlock()
	if !found {
		l.ready <- a
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
