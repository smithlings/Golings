# Triage: the bike hire

Ten pieces of code from a company that hires out bikes at stations in the city.
For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input or timing that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. New software for the locks

Every bike has a lock that needs an update tonight. The server takes up to 20 bike
numbers in one call, and `send` makes that call. `waitTurn` waits until the server has
time for another one.

```go
func UpdateLocks(bikes []string, waitTurn func(), send func(batch []string)) {
	var wg sync.WaitGroup
	var batch []string
	for len(bikes) > 0 {
		n := min(20, len(bikes))
		batch, bikes = bikes[:n], bikes[n:]
		wg.Go(func() {
			waitTurn()
			send(batch)
		})
	}
	wg.Wait()
}
```

Verdict: broken
Why: batch is declared once, outside the loop, and all goroutines read it
Sure: 90%

## 2. What does this station charge?

`ask` calls the computer at a station, which can take up to a minute. Many visitors
use the website at once. A price that was asked before has to appear immediately.
The constructor makes the map.

```go
type Prices struct {
	mu    sync.Mutex
	known map[string]int
	ask   func(station string) (int, error)
}

func (p *Prices) Of(station string) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cents, ok := p.known[station]; ok {
		return cents, nil
	}
	cents, err := p.ask(station)
	if err != nil {
		return 0, err
	}
	p.known[station] = cents
	return cents, nil
}
```

Verdict: broken
Why: the lock is held during the slow call, so known prices wait as well
Sure: 90%

## 3. A hundred free rides

On opening day the first 100 riders ride free, and nobody after them. The program
makes one `Promo`, and many requests call `Free` at the same time, once per rider.

```go
type Promo struct {
	riders atomic.Int64
}

func (p *Promo) Free() bool {
	return p.riders.Add(1) <= 100
}
```

Verdict: fine
Why: Add counts and returns the new number in one step
Sure: 90%

## 4. The page of a station

Both functions ask another server, so they run at the same time. If either of them
fails, the visitor must get an error and not a page with a wrong number.

```go
type Page struct {
	Bikes int
	Price int
}

func LoadPage(bikes, price func() (int, error)) (Page, error) {
	var page Page
	var err error
	var wg sync.WaitGroup
	wg.Go(func() { page.Bikes, err = bikes() })
	wg.Go(func() { page.Price, err = price() })
	wg.Wait()
	return page, err
}
```

Verdict: broken
Why: both goroutines write err, and a nil can replace a real error
Sure: 90%

## 5. The map on the website

The map shows how many bikes each station has, and a number that is a few minutes old
is good enough. The code of the website calls `KeepFresh`. `load` asks the stations and
returns within a minute, with the last known number for a station that does not answer.

```go
type Map struct {
	mu    sync.Mutex
	bikes map[string]int
}

func (m *Map) KeepFresh(load func() map[string]int) {
	go func() {
		for {
			bikes := load()
			m.mu.Lock()
			m.bikes = bikes
			m.mu.Unlock()
			time.Sleep(time.Minute)
		}
	}()
}
```

Verdict: depends
Why: it never ends. Is it called once at the start, or for every visitor?
Sure: 90%

## 6. Paying for a bike

`charge` asks the card company, which takes a few seconds. Nobody may pay for a
bike that somebody else gets, and a refused card must not cost the station a bike.
It is all right to hear "no bikes" while another customer pays for the last one.

```go
func (s *Station) Rent(charge func() error) error {
	s.mu.Lock()
	if s.bikes == 0 {
		s.mu.Unlock()
		return ErrNoBikes
	}
	s.bikes--
	s.mu.Unlock()

	if err := charge(); err != nil {
		s.mu.Lock()
		s.bikes++
		s.mu.Unlock()
		return err
	}
	return nil
}
```

Verdict: fine
Why: the check and the change are under one lock, before the slow call
Sure: 90%

## 7. Closing the day

A timer starts this program at midnight. `main` calls `CloseDay`, logs the error if
there is one, and ends. The owner reads the report in her mail the next morning.

```go
func CloseDay(report string, save, mail func(string) error) error {
	go mail(report)
	return save(report)
}
```

Verdict: broken
Why: nothing waits for the mail, and the program ends first
Sure: 90%

## 8. Bikes and price

The website asks one server for the number of bikes at a station and another for the
price, both at the same time. When either of them fails, the visitor must see an
error and never a page with a wrong number.

```go
type Page struct {
	Bikes int
	Price int
}

func LoadPage(bikes, price func() (int, error)) (Page, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var page Page
	var err error
	wg.Go(func() {
		n, e := bikes()
		mu.Lock()
		defer mu.Unlock()
		page.Bikes, err = n, e
	})
	wg.Go(func() {
		cents, e := price()
		mu.Lock()
		defer mu.Unlock()
		page.Price, err = cents, e
	})
	wg.Wait()
	return page, err
}
```

Verdict: broken
Why: the one that finishes last decides err, and its nil replaces a real error
Sure: 90%

## 9. Which bikes did not open?

For a group tour, all the bikes of the group are unlocked at once. The guide gets a
sorted list of the ones that failed.

```go
func UnlockAll(bikes []string, unlock func(bike string) error) []string {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		failed []string
	)
	for _, bike := range bikes {
		wg.Go(func() {
			if err := unlock(bike); err != nil {
				mu.Lock()
				failed = append(failed, bike)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.Sort(failed)
	return failed
}
```

Verdict: fine
Why: bike is new in each iteration, and nobody writes failed after Wait
Sure: 90%

## 10. The last bike at the harbour

`charge` asks the card company, which takes a few seconds. Many customers rent at the
same time, and nobody may pay for a bike that somebody else gets.

```go
func (s *Station) Rent(charge func() error) error {
	s.mu.Lock()
	bikes := s.bikes
	s.mu.Unlock()
	if bikes == 0 {
		return ErrNoBikes
	}

	if err := charge(); err != nil {
		return err
	}

	s.mu.Lock()
	s.bikes--
	s.mu.Unlock()
	return nil
}
```

Verdict: broken
Why: two customers can both see the last bike and both pay for it
Sure: 90%

## Next time
