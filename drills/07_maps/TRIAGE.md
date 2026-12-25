# Drill: maps

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. Neighbours in a row

The gardens of a club lie in rows. For the summer party, the club needs the owners in
each row, in the order of the list.

```go
type Plot struct {
	Row   int
	Owner string
}

func Rows(plots []Plot) map[int][]string {
	rows := map[int][]string{}
	for _, p := range plots {
		rows[p.Row] = append(rows[p.Row], p.Owner)
	}
	return rows
}
```

## 2. The harvest of a year

A garden club weighs what its members harvest and adds it up for each kind of vegetable
at the end of the year.

```go
type Basket struct {
	Crop  string
	Grams int
}

func Harvest(baskets []Basket) map[string]int {
	var total map[string]int
	for _, b := range baskets {
		total[b.Crop] += b.Grams
	}
	return total
}
```

## 3. The first boards

A team arrives as one line of text with at least four names, the strongest first. Other
packages, which you have not seen, ask for the first one to four boards, and some of
them sort what they get. The order in the team must stay.

```go
type Team struct {
	players []string
}

func ParseTeam(line string) *Team {
	names := strings.Split(line, ",")
	return &Team{players: names}
}

func (t *Team) First(n int) []string {
	return slices.Clone(t.players[:n])
}
```

## 4. Who has the key?

A garden club writes down who has borrowed the key of the shed. All values of type
`Shed` come from `OpenShed`, which reads them from the disk.

```go
type Shed struct {
	Name     string
	Borrowed map[string]string // key number to member
}

func (s *Shed) Lend(key, member string) {
	s.Borrowed[key] = member
}
```

## 5. Counting the votes

Listeners vote for songs by phone. Each song gets a function that counts one vote for it
and returns how many votes the song has so far.

```go
func VoteCounters(songs int) []func() int {
	counters := make([]func() int, songs)
	votes := 0
	for i := range counters {
		counters[i] = func() int {
			votes++
			return votes
		}
	}
	return counters
}
```

## 6. A tool is thrown away

Each garden can have a list of its own tools. Most gardens have none, and for them the
program uses `Garden{Name: name}`. A broken tool is taken off the list. Nothing should
happen if it was never on it.

```go
type Garden struct {
	Name  string
	tools map[string]bool
}

func (g *Garden) Discard(tool string) {
	delete(g.tools, tool)
}

func (g *Garden) Has(tool string) bool {
	return g.tools[tool]
}
```

## 7. Seeds to swap

Members of a garden club offer seeds that they have too many of. A new `Swap{}` must
work without a constructor.

```go
type Swap struct {
	offers map[string]int
}

func (s Swap) Offer(seed string, bags int) {
	if s.offers == nil {
		s.offers = map[string]int{}
	}
	s.offers[seed] += bags
}

func (s Swap) Bags(seed string) int { return s.offers[seed] }
```
