# Drill: library design

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. Better names

A package gives the times of the tides, and many boat apps that you cannot see use it.
The author finds the names in this signature unclear. The first block is the published
version, the second one the next minor version.

```go
func Next(p string, t time.Time) (time.Time, error) {
	return search(p, t)
}
```

```go
func Next(port string, after time.Time) (high time.Time, err error) {
	return search(port, after)
}
```

## 2. No copy, please

A package gives the times of the tides, and many boat apps use it. They get a `Tide`
from it and show it with `fmt.Println(tide)`. The author has read that a pointer
receiver saves a copy. The first block is the published version, the second one the next
minor version.

```go
type Tide struct {
	Hour, Minute int
	Metres       float64
}

func (t Tide) String() string {
	return fmt.Sprintf("%02d:%02d %.1f m", t.Hour, t.Minute, t.Metres)
}
```

```go
type Tide struct {
	Hour, Minute int
	Metres       float64
}

func (t *Tide) String() string {
	return fmt.Sprintf("%02d:%02d %.1f m", t.Hour, t.Minute, t.Metres)
}
```

## 3. What does it cost together?

A seed shop adds up the price of several bags. `s.Price` sends one query, which takes
about 5 ms. An answer within half a second is good enough. Several programs call
`Total`.

```go
func (s *Store) Total(ctx context.Context, ids []int) (int, error) {
	total := 0
	for _, id := range ids {
		cents, err := s.Price(ctx, id)
		if err != nil {
			return 0, fmt.Errorf("price of %d: %w", id, err)
		}
		total += cents
	}
	return total, nil
}
```

## 4. An error that says more

A package gives the times of the tides. Two programs of the same company use it, and you
have not seen their code. Both treat an unknown port in a special way. The first block
is the published version, the second one the next minor version.

```go
var ErrNoPort = errors.New("no such port")

func Find(name string) (Port, error) {
	p, ok := ports[name]
	if !ok {
		return Port{}, ErrNoPort
	}
	return p, nil
}
```

```go
var ErrNoPort = errors.New("no such port")

func Find(name string) (Port, error) {
	p, ok := ports[name]
	if !ok {
		return Port{}, fmt.Errorf("find %q: %w", name, ErrNoPort)
	}
	return p, nil
}
```

## 5. Several days, if you like

A package gives the times of the tides, and many boat apps that you cannot see use it.
Some of them keep the function in a field of type `func(port string) []float64`, so that
their tests can put another one there. The first block is the published version, the
second one the next minor version.

```go
// Heights returns the heights of today.
func Heights(port string) []float64 {
	return load(port, 1)
}
```

```go
// Heights returns the heights of today, or of as many days as you ask for.
func Heights(port string, days ...int) []float64 {
	if len(days) == 0 {
		return load(port, 1)
	}
	return load(port, days[0])
}
```

## 6. What does the moon do?

A package gives the times of the tides, and many boat apps use it. They get every `Tide`
from this package, read its fields by name, and do nothing else with it. That is also
what the documentation asks for. The first block is the published version, the second
one the next minor version.

```go
type Tide struct {
	Time   time.Time
	Metres float64
}
```

```go
type Tide struct {
	Time   time.Time
	Moon   string // "new", "half" or "full"
	Metres float64
}
```

## 7. One more kind of tide

A package gives the times of the tides, and many boat apps use it. They store the `Kind`
of a tide as a number in their own databases. The author adds a kind and puts it where
it belongs by height. The first block is the published version, the second one the next
minor version.

```go
type Kind int

const (
	Low Kind = iota
	High
)
```

```go
type Kind int

const (
	Low Kind = iota
	Middle
	High
)
```
