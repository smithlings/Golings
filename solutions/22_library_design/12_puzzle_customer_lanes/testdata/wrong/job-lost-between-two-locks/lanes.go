// Wrong: the lane is found empty under its own lock and removed under another. A job added in between is lost.

package lanes

import "sync"

type Lanes struct {
	open  sync.WaitGroup
	place chan struct{}
	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct {
	mu   sync.Mutex
	jobs []func()
}

func New(limit int) *Lanes {
	return &Lanes{place: make(chan struct{}, limit), lanes: map[string]*lane{}}
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	q, ok := l.lanes[customer]
	if ok {
		l.mu.Unlock()
		q.mu.Lock()
		q.jobs = append(q.jobs, job)
		q.mu.Unlock()
		return
	}
	defer l.mu.Unlock()
	q = &lane{jobs: []func(){job}}
	l.lanes[customer] = q
	go l.run(customer, q)
}

func (l *Lanes) run(customer string, q *lane) {
	for {
		q.mu.Lock()
		if len(q.jobs) == 0 {
			q.mu.Unlock()
			l.mu.Lock()
			delete(l.lanes, customer)
			l.mu.Unlock()
			return
		}
		job := q.jobs[0]
		q.jobs = q.jobs[1:]
		q.mu.Unlock()
		l.place <- struct{}{}
		job()
		<-l.place
		l.open.Done()
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
