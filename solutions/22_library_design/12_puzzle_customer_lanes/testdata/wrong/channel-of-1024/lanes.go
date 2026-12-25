// Wrong: Add blocks when 1024 jobs of a customer wait.

package lanes

import "sync"

type Lanes struct {
	open  sync.WaitGroup
	place chan struct{}
	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct {
	jobs chan func()
	n    int
}

func New(limit int) *Lanes {
	return &Lanes{place: make(chan struct{}, limit), lanes: map[string]*lane{}}
}

func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	if q, ok := l.lanes[customer]; ok {
		q.n++
		l.mu.Unlock()
		q.jobs <- job
		return
	}
	q := &lane{jobs: make(chan func(), 1024), n: 1}
	q.jobs <- job
	l.lanes[customer] = q
	l.mu.Unlock()
	go l.run(customer, q)
}

func (l *Lanes) run(customer string, q *lane) {
	for {
		l.mu.Lock()
		if q.n == 0 {
			delete(l.lanes, customer)
			l.mu.Unlock()
			return
		}
		q.n--
		l.mu.Unlock()
		job := <-q.jobs
		l.place <- struct{}{}
		job()
		<-l.place
		l.open.Done()
	}
}

func (l *Lanes) Wait() { l.open.Wait() }
