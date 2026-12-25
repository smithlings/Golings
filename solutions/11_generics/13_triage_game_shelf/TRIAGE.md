# Triage: the game shelf

Ten pieces of code from the program of a board game club. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Not rated yet

Members give each game a rating from 0 to 10, and 0 is given to games that nobody wants to
play again. The map holds the ratings that exist. The page of a game shows the number that
`Rating` returns, or "not rated yet" when that number is 0.

```go
func Rating[K comparable](ratings map[K]int, game K) int {
	return ratings[game]
}
```

Verdict: broken
Why: 0 is a rating that is really given, and also what a map returns for a missing game
Sure: 90%

## 2. A referee at each table

For the club evening the players are split into tables of four. After that, each table
gets a referee, who is added to the end of its list. No player may be lost, and `players`
is not used again. The documentation of `slices.Chunk` says: "All sub-slices are clipped
to have no capacity beyond the length."

```go
func Tables(players []string, referees []string) [][]string {
	var tables [][]string
	for table := range slices.Chunk(players, 4) {
		tables = append(tables, append(table, referees[len(tables)]))
	}
	return tables
}
```

Verdict: fine
Why: slices.Chunk cuts the capacity as well, so append copies
Sure: 70%

## 3. How long does it take?

After each game the players write down how long it took, in whole minutes or as hours such
as 1.5. The page shows the average with one digit after the point. The list is never empty
here.

```go
type Number interface {
	~int | ~float64
}

func Average[T Number](times []T) float64 {
	var sum T
	for _, t := range times {
		sum += t
	}
	return float64(sum / T(len(times)))
}
```

Verdict: broken
Why: with int the division drops the rest before the conversion
Sure: 90%

## 4. The list by year

The page "our games by year" shows what `ByKey` returns. The caller has the games in a
slice, in the order in which the club bought them.

```go
func ByKey[T any, K cmp.Ordered](items []T, key func(T) K) []T {
	slices.SortStableFunc(items, func(a, b T) int {
		return cmp.Compare(key(a), key(b))
	})
	return items
}
```

Verdict: depends
Why: it sorts the slice of the caller. Is the order of buying needed afterwards?
Sure: 80%

## 5. A box for the evening

The box for a club evening holds the standard games and one more that the host picks. The
program keeps one set of standard games and calls `Box` for every evening.

```go
type Set[T comparable] struct {
	items map[T]bool
}

func Box[T comparable](standard Set[T], extra T) Set[T] {
	box := standard
	box.items[extra] = true
	return box
}
```

Verdict: broken
Why: the copied struct shares its map with the standard set, so every extra stays in it
Sure: 90%

## 6. Games in the program itself

The rules of three classic games are part of the program, as JSON in a constant. They are
read once, before anything else happens. A test loads the package, so it runs these lines
too.

```go
var classics = must(parse(classicsJSON))

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
```

Verdict: fine
Why: the data is fixed in the program, so an error is a mistake in the code and shows at the first start
Sure: 80%

## 7. Lent games leave the shelf

In the evening `RemoveLent` goes through the shelf and takes out each game that is lent.
After that the shelf must hold exactly the games that are there.

```go
type Shelf[T comparable] struct{ games []T }

func (s *Shelf[T]) All() iter.Seq[T] {
	return slices.Values(s.games)
}

func (s *Shelf[T]) Remove(game T) {
	s.games = slices.DeleteFunc(s.games, func(g T) bool { return g == game })
}

func (s *Shelf[T]) RemoveLent(lent func(T) bool) {
	for game := range s.All() {
		if lent(game) {
			s.Remove(game)
		}
	}
}
```

Verdict: broken
Why: Remove shifts the games in the array that the loop is walking over, so the next one is skipped
Sure: 85%

## 8. Guests of last year

The club keeps the last visit of each guest, as a year. Once a year everybody who has not
come since `year` is forgotten. Nothing else uses the map at that time.

```go
func Forget[K comparable](visits map[K]int, year int) {
	for guest := range maps.Keys(visits) {
		if visits[guest] < year {
			delete(visits, guest)
		}
	}
}
```

Verdict: fine
Why: deleting during a loop over a map is allowed, and the order does not matter here
Sure: 75%

## 9. The best of the evening

In some games points can go below zero. `Best` returns the highest result of an evening,
and false when nobody played.

```go
func Best[T cmp.Ordered](points []T) (T, bool) {
	var best T
	for i, p := range points {
		if i == 0 || p > best {
			best = p
		}
	}
	return best, len(points) > 0
}
```

Verdict: fine
Why: the first result always replaces the zero value, and the bool covers the empty evening
Sure: 80%

## 10. The poster for the evening

The poster lists the names of all games in capital letters. At noon the program calls
`Capitals` and keeps the result, and at six it prints it. In the afternoon somebody may
still correct a name in `games` or sort them in another way. The poster has to show the
games as they were at noon.

```go
func Capitals(games []string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, game := range games {
			if !yield(strings.ToUpper(game)) {
				return
			}
		}
	}
}
```

Verdict: broken
Why: an iterator reads the slice when it is ranged over, at six, and not at noon
Sure: 75%

## Next time
