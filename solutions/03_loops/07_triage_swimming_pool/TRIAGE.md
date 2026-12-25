# Triage: the swimming pool

Ten loops from the program of a swimming pool. Some work on a list, such as []int, which
holds values of one type in a row. Chapter 05 is about lists. A function can also be
handed over as an argument, and is then called by its name there. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Tickets by the half hour

A guest pays two euros for each half hour that has begun. 30 minutes cost 200 cents, and
31 minutes cost 400. `minutes` is never negative.

```go
func Price(minutes int) int {
	cents := 0
	for minutes > 0 {
		minutes -= 30
		cents += 200
	}
	return cents
}
```

Verdict: fine
Why: after 30 minutes nothing is left, and one minute more starts another round
Sure: 80%

## 2. Filling the pool

In spring the pool is filled up to 1.8 metres. After each 0.1 metres the program calls
`test`, which looks at the water and takes a few minutes. After the last test, at 1.8
metres, the function returns and the water is turned off. A float64 cannot hold most
fractions, and has the nearest number that it can hold instead.

```go
func Fill(test func(level float64)) {
	for level := 0.1; level != 1.8; level += 0.1 {
		test(level)
	}
	test(1.8)
}
```

Verdict: broken
Why: the sum of many 0.1 is not exactly 1.8, so the loop never sees its end
Sure: 85%

## 3. A free locker

The lockers have numbers on their doors, from 1 on. `taken` has one value for each locker,
in the order of the doors. When all of them are taken, the desk expects 0 and tells the
guest to wait.

```go
func FreeLocker(taken []bool) int {
	for i, t := range taken {
		if !t {
			return i + 1
		}
	}
	return 0
}
```

Verdict: fine
Why: the doors start at 1, so 0 can only mean that all are taken
Sure: 80%

## 4. Water temperatures

Each pool has a sensor. When one is being repaired, it reports -1. The screen at the
entrance should show 0 there, so this runs before the numbers are shown. `temps` is the
list that the screen reads.

```go
func HideRepairs(temps []int) {
	for _, t := range temps {
		if t < 0 {
			t = 0
		}
	}
}
```

Verdict: broken
Why: only the loop variable becomes 0, and the list keeps its -1
Sure: 90%

## 5. A name on the board

At a competition a board shows the name of the swimmer. It has a row of cells, and `put`
lights up one character in one cell, counted from 0. The swimmers come from many
countries. A cell that gets nothing stays dark.

```go
func Show(name string, put func(cell int, letter rune)) {
	for i, letter := range name {
		put(i, letter)
	}
}
```

Verdict: broken
Why: i counts bytes, so there is a dark cell after each ö
Sure: 85%

## 6. The pump at night

The pump cleans the water at night, from 22:00 until 6:00. The program calls `start` once
for each full hour in which the pump should run, from 22 to 5. Hours are numbers from 0 to
23.

```go
func Night(start func(hour int)) {
	for hour := 22; hour != 6; hour = (hour + 1) % 24 {
		start(hour)
	}
}
```

Verdict: fine
Why: it counts 22, 23, 0 and so on, and hits the 6 exactly
Sure: 75%

## 7. The robot that cleans

At night a robot cleans the lanes, one after the other. A lane that is closed for repairs
has to be left out. Lanes have the numbers from 1 on.

```go
func Clean(lanes int, closed func(lane int) bool, clean func(lane int)) {
	lane := 1
	for lane <= lanes {
		if closed(lane) {
			continue
		}
		clean(lane)
		lane++
	}
}
```

Verdict: broken
Why: continue skips lane++, so the loop asks about the closed lane for ever
Sure: 90%

## 8. How many visitors a day?

The office wants to know how many visitors come on an average day on which the pool is
open. `visitors` has a number for each day of the season. Halves may be dropped.

```go
func Average(visitors []int) int {
	sum, days := 0, 0
	for _, v := range visitors {
		if v == 0 {
			continue
		}
		sum += v
		days++
	}
	if days == 0 {
		return 0
	}
	return sum / days
}
```

Verdict: depends
Why: was the pool closed on a day with 0, or open and empty?
Sure: 80%

## 9. The money of a day

The till writes a file during the day, with an amount in cents on each line. The office
adds them up in the evening. The last lines of the file are sometimes not numbers.

```go
func Total(lines []string) int {
	total := 0
	for _, line := range lines {
		cents, err := strconv.Atoi(line)
		if err != nil {
			break
		}
		total += cents
	}
	return total
}
```

Verdict: depends
Why: are these lines remarks, or amounts that were damaged?
Sure: 80%

## 10. A sudden change

The water is measured every ten minutes. When it gets warmer or colder by more than 2
degrees from one reading to the next, the heating needs a look. `max` and `min` return the
larger and the smaller of two numbers. In the morning there are no readings yet.

```go
func Sudden(temps []int) bool {
	for i := 1; i < len(temps); i++ {
		if max(temps[i], temps[i-1])-min(temps[i], temps[i-1]) > 2 {
			return true
		}
	}
	return false
}
```

Verdict: fine
Why: it looks back from the second reading on, so every pair is compared once
Sure: 75%

## Next time
