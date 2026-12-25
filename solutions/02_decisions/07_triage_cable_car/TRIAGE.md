# Triage: the cable car

Ten decisions from the program of a cable car. Two of them use a struct, which chapter 06
explains. A struct is one value with several named fields, and like a variable, each field
has the zero value of its type until something is put into it. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. A line from the wind meter

The wind meter on the mountain sends a line of text every ten seconds, such as `48`, the
wind in km/h. When there is ice on it, the line is `---`. The cable car may only run while
the wind is known to be 60 or less. When `MustStop` returns true, the motor stops.

```go
func MustStop(line string) bool {
	kmh, err := strconv.Atoi(line)
	return err == nil && kmh > 60
}
```

Verdict: broken
Why: a line that is no number gives false, and the cable car goes on without knowing the wind
Sure: 90%

## 2. The night fare

The last cabins run at night. From 22:00 until 4:59 a ticket costs three euros more. The
hour comes from the clock of the till and is a number from 0 to 23.

```go
func NightFare(hour int) bool {
	return hour >= 22 || hour < 5
}
```

Verdict: fine
Why: the night has two parts, one before midnight and one after, and either is enough
Sure: 80%

## 3. Names on the season ticket

A season ticket shows the name of the guest. The big letters have room for 20 characters.
A name with more than 20 is printed in small letters, and all others in big ones. Guests
come from many countries and type their names themselves.

```go
func SmallLetters(name string) bool {
	return len(name) > 20
}
```

Verdict: broken
Why: an é takes two bytes, so some names with 20 characters or fewer count as too long
Sure: 90%

## 4. A ticket for a group

Groups of 10 to 40 people get a cheaper ticket. The cashier types the number into a field.
When `GroupTicket` returns false, the till says "no group ticket", and the cashier looks
at the field again. When the text is no number, `Atoi` returns 0 next to its error. When
the number is too large for an int, it returns the largest int.

```go
func GroupTicket(field string) bool {
	n, _ := strconv.Atoi(field)
	return n >= 10 && n <= 40
}
```

Verdict: fine
Why: what Atoi returns next to an error, 0 or the largest int, is outside 10 to 40
Sure: 75%

## 5. People in one cabin

The staff can limit the number of people in one cabin, for example when a school class
comes. The limit stands in the settings. A setting that nobody has filled in arrives here
as 0, and then the usual 8 people may enter.

```go
func Limit(setting int) int {
	if setting == 0 {
		return 8
	}
	return setting
}
```

Verdict: depends
Why: does anybody write 0 to close a cabin? Then 0 is an answer and not a gap
Sure: 80%

## 6. Two doors

Before a cabin leaves, the program makes two new values of type `Door`, and the sensor of
each door fills in one of them. A sensor that is broken sends nothing. The cabin may leave
only if both doors are known to be closed.

```go
type Door struct {
	Side   string
	Closed bool
}

func MayLeave(front, back Door) bool {
	return front.Closed && back.Closed
}
```

Verdict: fine
Why: without a message Closed stays false, and then the cabin does not leave
Sure: 75%

## 7. Paying with coins

The till adds up the coins of a guest and opens the gate as soon as the price is paid.
This is the check for three coins. All amounts are in euros, such as 0.50, and the
smallest coin that the till takes is 0.10. Most fractions do not fit into a float64, and
then it holds the nearest number that does.

```go
func Paid(first, second, third, price float64) bool {
	return first+second+third >= price
}
```

Verdict: broken
Why: 0.50+0.20+0.10 is a little less than 0.80 as a float64, so the gate stays closed
Sure: 85%

## 8. Lamps on the pillars

The lamps on the pillars warn aeroplanes. They have to be on from 18:00 until 5:59. The
hour is a number from 0 to 23, and the program asks once a minute.

```go
func LampsOn(hour int) bool {
	return hour >= 18 && hour < 6
}
```

Verdict: broken
Why: no hour is both 18 or more and less than 6, so the lamps stay off all night
Sure: 90%

## 9. Is the rope free?

Before each start the program makes two new values of type `Rope`, one for the way up and
one for the way down. The guard on each side looks at his rope and reports by radio, and
the report fills in the value. In fog the radio sometimes fails. The cable car may start
only if both ropes are known to be free.

```go
type Rope struct {
	Guard   string
	Blocked bool
}

func MayStart(up, down Rope) bool {
	return !up.Blocked && !down.Blocked
}
```

Verdict: broken
Why: without a report Blocked is false, which counts as free
Sure: 85%

## 10. Nearly full

The screen at the entrance says "nearly full" as soon as at least 80% of the places in a
cabin are taken. There are cabins for 4, 8 and 35 people.

```go
func NearlyFull(taken, places int) bool {
	return taken*100/places >= 80
}
```

Verdict: fine
Why: it multiplies first, and rounding down does not change on which side of 80 a value lies
Sure: 75%

## Next time
