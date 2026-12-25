// A few jobs at once, but never two of the same customer.
//
// A photo lab changes albums for its customers: add a page, turn a picture,
// print. A change needs a lot of memory, so only a few may run at once. And the
// changes of one customer have to run in the order in which they came, one at a
// time. Otherwise the album is printed before the page is in it.
//
// The package below is for all programs of the lab. For now it starts every job at
// once.
//
// Several solutions are good. Fill in PREDICT.md first. The tests come in the
// order in which the parts are usually solved, so look at the first one that
// fails.
//
// Done when: on Lanes from New(limit),
//
//   - Add takes a job for a customer and returns at once, however many are
//     waiting. It may be called from several goroutines, and from within a job.
//   - every job runs once. Wait returns when all of them have finished. While somebody
//     waits, only the jobs themselves add more.
//   - never more than limit jobs run at the same time.
//   - the jobs of one customer run one at a time, in the order in which they were
//     added.
//   - no job waits without need. While fewer than limit jobs run, every
//     customer who has jobs waiting has one running.
//   - a customer whose jobs are done leaves nothing behind, neither a goroutine
//     nor memory, also while others are still busy. The lab has a new one every few
//     seconds, for years. Up to limit goroutines that work for everybody may stay.
//
// The limit is at least 1, no job panics, and nobody shuts Lanes down.
// When several customers wait for the same free place, any of them may be next.
package lanes

import "sync"

// Lanes runs jobs, each customer's in a lane of their own.
type Lanes struct {
	places chan struct{} // one for each job that is running
	open   sync.WaitGroup

	mu      sync.Mutex
	waiting map[string][]func() // has an entry for each customer whose lane is running
}

// New returns Lanes that run at most limit jobs at the same time.
func New(limit int) *Lanes {
	return &Lanes{places: make(chan struct{}, limit), waiting: map[string][]func(){}}
}

// Add takes a job for a customer and returns at once.
func (l *Lanes) Add(customer string, job func()) {
	l.open.Add(1)
	l.mu.Lock()
	defer l.mu.Unlock()
	jobs, running := l.waiting[customer]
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
		delete(l.waiting, customer)
		return nil, false
	}
	job, jobs[0] = jobs[0], nil
	l.waiting[customer] = jobs[1:]
	return job, true
}
