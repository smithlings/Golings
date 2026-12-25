# Drill: functions and closures

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. What comes next

A radio station prepares its announcements before the show. The moderator calls the
functions one after the other during the show, and each has to name its own song.

```go
func Announcements(songs []string) []func() string {
	var out []func() string
	var i int
	for i = range songs {
		out = append(out, func() string {
			return "Next: " + songs[i]
		})
	}
	return out
}
```

## 2. Who is singing?

A radio station gets its songs as lines of text, such as `Beyoncé - Déjà Vu`. They come
from many countries. Each line holds ` - ` exactly once, between the artist and the
song. The website shows the artist alone.

```go
func Artist(line string) string {
	i := strings.Index(line, " - ")
	if i < 0 {
		return line
	}
	return line[:i]
}
```

## 3. From one song to the next

At the end of a song the next one begins, and for some seconds both are heard. Sound is
a long row of numbers from -32768 to 32767, and a loud song uses all of them. `Mix` gets
one number of each song and returns the middle of the two.

```go
func Mix(ending, beginning int16) int16 {
	sum := ending + beginning
	return sum / 2
}
```

## 4. The log of the show

After each show the log must say how many songs were played, also when a song could not
be played and the show stopped early.

```go
func Show(songs []string, play func(string) error, log func(string)) (played int, err error) {
	defer func() { log(fmt.Sprintf("%d songs played", played)) }()
	for _, song := range songs {
		if err := play(song); err != nil {
			return played, err
		}
		played++
	}
	return played, nil
}
```

## 5. Guests on the phone

In a morning show the moderator talks to up to twelve guests on the phone, one after the
other. The studio has four lines. `call` waits until a line is free, and it returns a
function that hangs up. A line must be given back even if `talk` panics.

```go
func Interviews(guests []string, call func(guest string) (hangUp func()), talk func(guest string)) {
	for _, guest := range guests {
		hangUp := call(guest)
		defer hangUp()
		talk(guest)
	}
}
```

## 6. Two prices for a spot

A radio spot costs twice as much at the weekend. The office gets both functions once and
uses them all year. `perSecond` is the price in cents on a weekday.

```go
func SpotPrices(perSecond int) (weekday, weekend func(seconds int) int) {
	weekday = func(seconds int) int { return seconds * perSecond }
	perSecond *= 2
	weekend = func(seconds int) int { return seconds * perSecond }
	return weekday, weekend
}
```

## 7. A show in three rooms

Once a year a radio station makes a show in two or three rooms, and it needs all of them
until the end of the show. `book` returns a function that gives the room back, or an
error if the room is taken. Every room that was booked must be given back, also when the
show does not take place.

```go
func Broadcast(rooms []string, book func(room string) (giveBack func(), err error), show func()) error {
	for _, room := range rooms {
		giveBack, err := book(room)
		if err != nil {
			return err
		}
		defer giveBack()
	}
	show()
	return nil
}
```

## 8. Stars for a song

Listeners of a radio station give a song one to five stars. The website shows one number
for each song in its chart list, the average of its stars, rounded down. `Stars` gets all
the stars that one song in the list has received.

```go
func Stars(votes ...int) int {
	sum := 0
	for _, v := range votes {
		sum += v
	}
	return sum / len(votes)
}
```
