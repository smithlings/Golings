// Wrong: goroutines that wait for a lock do not keep the order of the jobs.

package lanes

import "sync"

// Lanes runs jobs, each customer's in a lane of their own.
type Lanes struct {
	places chan struct{}
	open   sync.WaitGroup

	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

// New returns Lanes that run at most limit jobs at the same time.
func New(limit int) *Lanes {
	return &Lanes{places: make(chan struct{}, limit), locks: map[string]*sync.Mutex{}}
}

// Add starts a goroutine for the job.
func (l *Lanes) Add(customer string, job func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lock := l.locks[customer]
	if lock == nil {
		lock = new(sync.Mutex)
		l.locks[customer] = lock
	}
	l.open.Go(func() {
		lock.Lock()
		defer lock.Unlock()
		l.places <- struct{}{}
		defer func() { <-l.places }()
		job()
	})
}

// Wait returns when all jobs have finished.
func (l *Lanes) Wait() {
	l.open.Wait()
}
