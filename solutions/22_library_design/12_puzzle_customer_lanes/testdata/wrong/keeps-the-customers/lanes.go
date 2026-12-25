// Wrong: an empty queue stays in the map for ever.

package lanes

import "sync"

// Lanes runs jobs, each customer's in a lane of their own.
type Lanes struct {
	places chan struct{} // one for each job that is running
	open   sync.WaitGroup

	mu      sync.Mutex
	running map[string]bool
	waiting map[string][]func() // has an entry for each customer whose lane is running
}

// New returns Lanes that run at most limit jobs at the same time.
func New(limit int) *Lanes {
	return &Lanes{places: make(chan struct{}, limit), waiting: map[string][]func(){}, running: map[string]bool{}}
}

// Add puts job at the end of the customer's lane.
func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	defer l.mu.Unlock()
	jobs := l.waiting[customer]
	running := l.running[customer]
	l.running[customer] = true
	l.waiting[customer] = append(jobs, job)
	if !running {
		go l.run(customer)
	}
}

// Wait returns when all jobs have finished.
func (l *Lanes) Wait() {
	l.open.Wait()
}

// run works through the lane of a customer and ends when it is empty.
func (l *Lanes) run(customer string) {
	for {
		job, ok := l.next(customer)
		if !ok {
			return
		}
		// Only the first job of a lane gets here, so nobody holds a place and
		// waits for something else.
		l.places <- struct{}{}
		job()
		<-l.places
		l.open.Done()
	}
}

// next takes the first job out of a lane. An empty lane is removed under the same
// lock, so that Add either sees it running or starts a new one.
func (l *Lanes) next(customer string) (job func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	jobs := l.waiting[customer]
	if len(jobs) == 0 {
		l.waiting[customer] = jobs[:0]
		delete(l.running, customer)
		return nil, false
	}
	job, jobs[0] = jobs[0], nil
	l.waiting[customer] = jobs[1:]
	return job, true
}
