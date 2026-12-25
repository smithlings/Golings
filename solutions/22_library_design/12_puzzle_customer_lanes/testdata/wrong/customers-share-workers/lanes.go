// Wrong: a customer waits for a stranger while another worker is idle.

package lanes

import (
	"hash/maphash"
	"sync"
)

// Lanes runs jobs, each customer's in a lane of their own.
type Lanes struct {
	seed    maphash.Seed
	workers []worker
	open    sync.WaitGroup
}

type worker struct {
	mu   sync.Mutex
	jobs []func()
	busy bool
}

// New returns Lanes that run at most limit jobs at the same time.
func New(limit int) *Lanes {
	return &Lanes{seed: maphash.MakeSeed(), workers: make([]worker, limit)}
}

// Add gives the job to the worker of the customer.
func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	w := &l.workers[maphash.String(l.seed, customer)%uint64(len(l.workers))]
	w.mu.Lock()
	defer w.mu.Unlock()
	w.jobs = append(w.jobs, job)
	if !w.busy {
		w.busy = true
		go l.run(w)
	}
}

func (l *Lanes) run(w *worker) {
	for {
		w.mu.Lock()
		if len(w.jobs) == 0 {
			w.busy = false
			w.mu.Unlock()
			return
		}
		job := w.jobs[0]
		w.jobs = w.jobs[1:]
		w.mu.Unlock()
		job()
		l.open.Done()
	}
}

// Wait returns when all jobs have finished.
func (l *Lanes) Wait() {
	l.open.Wait()
}
