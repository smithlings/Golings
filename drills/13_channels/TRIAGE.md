# Drill: channels

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. Is any tank too warm?

An aquarium looks for a tank that is too warm. This runs every minute, and the program
runs for months. In summer there is such a tank nearly every day.

```go
func tanks(n int) <-chan int {
	numbers := make(chan int)
	go func() {
		defer close(numbers)
		for i := range n {
			numbers <- i + 1
		}
	}()
	return numbers
}

func TooWarm(n int, degrees func(tank int) float64) (tank int, found bool) {
	for tank := range tanks(n) {
		if degrees(tank) > 27 {
			return tank, true
		}
	}
	return 0, false
}
```

## 2. The pump falls silent

A keeper starts watching a pump, and the context ends when she stops. The pump sends on
`beats` every second. If it breaks, it sends nothing more and does not close the
channel. Then `alarm` must be called once. Keepers do this many times a day.

```go
func Watch(ctx context.Context, beats <-chan struct{}, alarm func()) {
	go func() {
		for {
			select {
			case <-beats:
			case <-time.After(10 * time.Second):
				alarm()
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}
```

## 3. When was the last service?

A table shows when each lift was last looked after. For a new lift the field is nil, and
the table should say "never".

```go
type Date struct{ Year, Month, Day int }

func (d Date) String() string { return fmt.Sprintf("%d-%02d-%02d", d.Year, d.Month, d.Day) }

type Lift struct {
	Name     string
	Serviced *Date
}

func Row(l Lift) string { return l.Name + ": " + cell(l.Serviced) }

func cell(v any) string {
	if v == nil {
		return "never"
	}
	return fmt.Sprint(v)
}
```

## 4. No answer from the sensor

An aquarium asks the sensor of each tank for the temperature once a minute, for months.
If there is no answer within five seconds, a keeper is told. `read` is a function from
the company that makes the sensor. Waiting goroutines must not pile up.

```go
func Temperature(read func() float64) (float64, error) {
	got := make(chan float64, 1)
	go func() { got <- read() }()
	select {
	case t := <-got:
		return t, nil
	case <-time.After(5 * time.Second):
		return 0, errors.New("no answer from the sensor")
	}
}
```

## 5. Light from eight to eight

The fish need light from 8 in the morning until 8 in the evening. `main` calls `KeepLit`
once at the start. The program runs until the computer is switched off. `lamp` and
`hour` return at once.

```go
func KeepLit(lamp func(on bool), hour func() int) {
	go func() {
		for {
			h := hour()
			lamp(h >= 8 && h < 20)
			time.Sleep(time.Minute)
		}
	}()
}
```

## 6. How many sheets?

A photo lab counts the sheets of an order for the bill, and `show` puts the number so
far on a screen. `Print` comes from the maker of the printers. It calls `printed` once
for each file, and it returns when all files are printed and the last call has ended.
The lab has four printers.

```go
type Printer interface {
	Print(files []string, printed func(file string, sheets int))
}

func Sheets(p Printer, files []string, show func(soFar int)) int {
	total := 0
	p.Print(files, func(file string, sheets int) {
		soFar := total + sheets
		show(soFar)
		total = soFar
	})
	return total
}
```

## 7. Three keepers

An aquarium feeds its fish every hour with three feeding machines at the same time.
`FeedAll` has to return when all tanks are done. The program runs all year.

```go
func FeedAll(tanks []string, feed func(tank string)) {
	next := make(chan string)
	var wg sync.WaitGroup
	for range 3 {
		go func() {
			for tank := range next {
				feed(tank)
				wg.Done()
			}
		}()
	}
	for _, tank := range tanks {
		wg.Add(1)
		next <- tank
	}
	wg.Wait()
}
```
