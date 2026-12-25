// Wrong: the customer is removed when the last job is taken, not when it is done. A job added meanwhile runs beside it.

package lanes

import "sync"

type Lanes struct {
	open  sync.WaitGroup
	place chan struct{}
	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct{ jobs []func() }

func New(limit int) *Lanes {
	return &Lanes{place: make(chan struct{}, limit), lanes: map[string]*lane{}}
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	defer l.mu.Unlock()
	if q, ok := l.lanes[customer]; ok {
		q.jobs = append(q.jobs, job)
		return
	}
	q := &lane{jobs: []func(){job}}
	l.lanes[customer] = q
	go l.run(customer, q)
}

func (l *Lanes) run(customer string, q *lane) {
	for {
		l.mu.Lock()
		if len(q.jobs) == 0 {
			delete(l.lanes, customer)
			l.mu.Unlock()
			return
		}
		job := q.jobs[0]
		q.jobs = q.jobs[1:]
		last := len(q.jobs) == 0
		if last {
			delete(l.lanes, customer)
		}
		l.mu.Unlock()
		l.place <- struct{}{}
		job()
		<-l.place
		l.open.Done()
		if last {
			return
		}
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
