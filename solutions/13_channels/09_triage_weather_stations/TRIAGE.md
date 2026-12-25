# Triage: the weather stations

Ten pieces of code from a program that listens to 40 weather stations in the
mountains. It runs for months without a restart. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input or timing that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. All stations in one channel

Each station has a driver that sends its readings on a channel and closes it in the
evening. `Merge` is called every morning and puts all of them into one channel. No
goroutine may be left over from the day before.

```go
func Merge(stations []<-chan Reading) <-chan Reading {
	out := make(chan Reading)
	var wg sync.WaitGroup
	for _, station := range stations {
		wg.Go(func() {
			for r := range station {
				out <- r
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
```

Verdict: depends
Why: does the caller read until the channel is closed, or stop earlier?
Sure: 90%

## 2. Writing down the temperature

`Record` saves every reading of one station, in degrees Celsius. `ctx` is cancelled
when the program stops. The driver closes the channel in the evening, when the station
goes to sleep.

```go
func Record(ctx context.Context, readings <-chan float64, save func(float64)) {
	for {
		select {
		case <-ctx.Done():
			return
		case celsius := <-readings:
			save(celsius)
		}
	}
}
```

Verdict: broken
Why: a closed channel is always ready and gives 0, so it saves zeros without end
Sure: 90%

## 3. The average of all stations

This runs every minute. `ask` always returns, with an error if the station does not
answer, and in winter that happens every day. An average without all the stations is
of no use, so one error is enough to give up. There is always at least one station.

```go
type answer struct {
	value float64
	err   error
}

func Average(stations []string, ask func(string) (float64, error)) (float64, error) {
	answers := make(chan answer)
	for _, station := range stations {
		go func() {
			value, err := ask(station)
			answers <- answer{value, err}
		}()
	}
	sum := 0.0
	for range stations {
		a := <-answers
		if a.err != nil {
			return 0, a.err
		}
		sum += a.value
	}
	return sum / float64(len(stations)), nil
}
```

Verdict: broken
Why: after an error nobody receives, and the other goroutines wait for ever
Sure: 90%

## 4. Too quiet up there

A station sends a reading every few seconds. When nothing has come for ten minutes,
somebody has to hear about it, and again after every ten more minutes of silence.
`time.After` returns a channel on which one value arrives when the time is up.

```go
func Watch(readings <-chan float64, alarm func()) {
	for {
		select {
		case _, ok := <-readings:
			if !ok {
				return
			}
		case <-time.After(10 * time.Minute):
			alarm()
		}
	}
}
```

Verdict: fine
Why: each reading starts a new ten minutes, and old timers are collected
Sure: 90%

## 5. Fetching the photos

Every station has a camera. Once an hour the program fetches all the photos, at most
four at a time, because the radio link is slow. A photo that cannot be fetched is logged
and left out. In a storm that happens to ten or more stations in the same hour.

```go
func FetchPhotos(stations []string, fetch func(string) ([]byte, error), save func(string, []byte)) {
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for _, station := range stations {
		slots <- struct{}{}
		wg.Go(func() {
			photo, err := fetch(station)
			if err != nil {
				log.Printf("photo of %s: %v", station, err)
				return
			}
			save(station, photo)
			<-slots
		})
	}
	wg.Wait()
}
```

Verdict: broken
Why: a failed fetch keeps its slot, and after four nothing starts any more
Sure: 90%

## 6. One station, right now

A web page shows the latest reading of one station. After two seconds at most the
visitor has to see a reading or the words "no answer". Another goroutine takes the
questions, and in a storm it may never reply. The code that builds the page calls
`Ask` and passes its context.

```go
type question struct {
	station string
	reply   chan Reading
}

func (h *Hub) Ask(ctx context.Context, station string) (Reading, error) {
	reply := make(chan Reading, 1)
	select {
	case h.questions <- question{station, reply}:
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	}
	select {
	case r := <-reply:
		return r, nil
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	}
}
```

Verdict: depends
Why: does the context of the page have a deadline of two seconds?
Sure: 90%

## 7. Two masts

A large station has two masts, and both are restarted at the same time. `send`
returns as soon as its context is done, or earlier. `Restart` must return within
five seconds and report what went wrong on either mast.

```go
func Restart(ctx context.Context, send func(ctx context.Context, mast string) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	north := make(chan error)
	go func() { north <- send(ctx, "north") }()
	south := send(ctx, "south")
	return errors.Join(<-north, south)
}
```

Verdict: fine
Why: send ends with the context, so the receive waits five seconds at most
Sure: 90%

## 8. The archive

All readings go to one file per station. The channel carries the readings of all
stations, every few seconds each, for as long as the program runs. `os.OpenFile` with
these flags opens a file for adding lines at its end, and creates it if it is missing.

```go
func Archive(dir string, readings <-chan Reading) error {
	for r := range readings {
		path := filepath.Join(dir, r.Station+".csv")
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := fmt.Fprintf(f, "%d,%.1f\n", r.Unix, r.Celsius); err != nil {
			return err
		}
	}
	return nil
}
```

Verdict: broken
Why: the function never returns, so no file is ever closed
Sure: 90%

## 9. The strongest wind

The cable cars stop in strong wind, so this runs every minute. `ask` always returns,
with an error if the station does not answer, and one error is enough to give up. The
program has to run for months.

```go
type answer struct {
	value float64
	err   error
}

func StrongestWind(stations []string, ask func(string) (float64, error)) (float64, error) {
	answers := make(chan answer, len(stations))
	for _, station := range stations {
		go func() {
			value, err := ask(station)
			answers <- answer{value, err}
		}()
	}
	strongest := 0.0
	for range stations {
		a := <-answers
		if a.err != nil {
			return 0, a.err
		}
		strongest = max(strongest, a.value)
	}
	return strongest, nil
}
```

Verdict: fine
Why: there is room for every answer, so each goroutine can send and end
Sure: 90%

## 10. The report at noon

At noon all 40 stations are asked, and their answers arrive on one channel that has
room for all of them. The radio transmits the report exactly ten seconds later, with
the stations that have answered by then. Many answer late, and some do not at all.

```go
func Collect(answers <-chan Reading, stations int) []Reading {
	var got []Reading
	limit := time.After(10 * time.Second)
	for len(got) < stations {
		select {
		case r := <-answers:
			got = append(got, r)
		case <-limit:
			return got
		}
	}
	return got
}
```

Verdict: fine
Why: one timer is made before the loop, so it counts for the whole wait
Sure: 90%

## Next time
