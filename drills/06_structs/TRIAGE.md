# Drill: structs and methods

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. The news on the hour

A radio station keeps one function for each news programme in the morning and calls them
later, each at its own time. The go.mod of the project says `go 1.27`.

```go
func News() []func() string {
	var out []func() string
	for hour := 6; hour < 10; hour++ {
		out = append(out, func() string {
			return fmt.Sprintf("Good morning, it is %d o'clock.", hour)
		})
	}
	return out
}
```

## 2. Who plays at which board

The order of the players in a chess team decides who sits at which board. The website
sorts the names from `Players` by the alphabet and shows them. After that, the arbiter
asks for the first board.

```go
type Team struct {
	players []string // the strongest first
}

func (t *Team) Players() []string { return t.players }

func (t *Team) Board(n int) string { return t.players[n-1] }
```

## 3. All games of the club

An archive holds the 40,000 games of a chess club. It is filled once, when the program
starts, and nothing in this package changes it later. Copying it for every call would be
too slow. `Games` is called by several other packages.

```go
type Archive struct {
	games []Game
}

// Games returns all games, the newest first.
func (a *Archive) Games() []Game { return a.games }
```

## 4. The score of a match

A chess club shows the score of a running match on a screen. The code of the screen
swaps the two numbers when the guests stand on the left. The match itself must not
change by that.

```go
type Match struct {
	score [2]int
}

func (m *Match) Win(side int) { m.score[side]++ }

func (m *Match) Score() [2]int { return m.score }
```

## 5. Ten, nine, eight

Before a live show the studio has to hear the last minutes count down: 3, 2, 1. `do`
belongs to the studio system. It calls every function that it is given exactly once, and
in the right order.

```go
func Countdown(minutes int, do func(task func()), say func(minutes int)) {
	for minutes > 0 {
		do(func() { say(minutes) })
		minutes--
	}
}
```

## 6. Three rounds in one evening

On a club evening three rounds are played at four tables. `draw` fills in who plays at
each table in this round. At the end, all three rounds are printed.

```go
type Round struct {
	tables []string
}

func NewRound(tables []string) Round { return Round{tables: tables} }

func Evening(draw func(round int, tables []string)) []Round {
	tables := make([]string, 4)
	var rounds []Round
	for n := range 3 {
		draw(n+1, tables)
		rounds = append(rounds, NewRound(tables))
	}
	return rounds
}
```
