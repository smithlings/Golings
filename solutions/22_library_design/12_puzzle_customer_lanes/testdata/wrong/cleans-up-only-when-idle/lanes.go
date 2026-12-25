// Wrong: customers stay until nobody has a job left. In a busy lab that is never.

package lanes

import "sync"

type Lanes struct {
	open  sync.WaitGroup
	place chan struct{}
	mu    sync.Mutex
	lanes map[string]*lane
	busy  int
}

type lane struct {
	jobs []func()
	idle bool
}

func New(limit int) *Lanes {
	return &Lanes{place: make(chan struct{}, limit), lanes: map[string]*lane{}}
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	defer l.mu.Unlock()
	if q, ok := l.lanes[customer]; ok {
		q.jobs = append(q.jobs, job)
		if q.idle {
			q.idle = false
			l.busy++
			go l.run(customer, q)
		}
		return
	}
	q := &lane{jobs: []func(){job}}
	l.lanes[customer] = q
	l.busy++
	go l.run(customer, q)
}

func (l *Lanes) run(customer string, q *lane) {
	for {
		l.mu.Lock()
		if len(q.jobs) == 0 {
			q.idle = true
			if l.busy--; l.busy == 0 {
				clear(l.lanes)
			}
			l.mu.Unlock()
			return
		}
		job := q.jobs[0]
		q.jobs = q.jobs[1:]
		l.mu.Unlock()
		l.place <- struct{}{}
		job()
		<-l.place
		l.open.Done()
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
