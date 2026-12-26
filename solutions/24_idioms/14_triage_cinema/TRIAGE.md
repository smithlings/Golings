# Triage: the cinema

Eleven pieces of code from the program of a small cinema. Each of them has something in
it that Go code usually does in another way, or that a reviewer would like to see changed.
The text says what the code has to do, and ends with what the reviewer wrote. For each
one decide:

- **fine**: only a matter of taste. The code does what the text promises,
- **broken**: a real problem. The code does something else, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Judge the code and not the reviewer, who can be right about the style and miss the
problem. Give yourself about a minute each and do not run the code. Write the verdict,
then why, then how sure you are, from 50% (a coin toss) to 100%. The percent sign locks
your answer, and the runner explains that case before you go on to the next.

## 1. Free seats

Every hall is made with `NewHall`, and one ticket desk uses it. `GetFree` has to count
each seat that was sold with `SetSold`.

The reviewer: "`this` and `Get` are not Go style, and the methods have no pointer
receiver."

```go
type Hall struct {
	seats int
	sold  map[string]bool
}

func NewHall(seats int) *Hall {
	return &Hall{seats: seats, sold: make(map[string]bool)}
}

func (this Hall) SetSold(seat string) {
	this.sold[seat] = true
}

func (this Hall) GetFree() int {
	return this.seats - len(this.sold)
}
```

Verdict: fine
Why: the copy of the Hall has the same map, and seats is only read
Sure: 90%

## 2. The school is not coming

This takes the cancelled bookings out of the list of the evening. The caller goes on
with the result and does not use the old slice. When a school cancels, it has a dozen
bookings one after the other.

The reviewer: "Nobody writes loops like this any more."

```go
func DropCancelled(bookings []Booking) []Booking {
	for i := 0; i < len(bookings); i++ {
		if bookings[i].Cancelled {
			bookings = append(bookings[:i], bookings[i+1:]...)
		}
	}
	return bookings
}
```

Verdict: broken
Why: after a cut the next booking moves to index i, and i++ jumps over it
Sure: 90%

## 3. The report of the evening

The report goes to a file on a network drive. When that drive is full, it sometimes
says so only at `Close`. The office must get an error then.

The reviewer: "A defer that changes a variable is hard to read."

```go
func WriteReport(w io.WriteCloser, report string) error {
	var err error
	defer func() {
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
	}()
	_, err = io.WriteString(w, report)
	return err
}
```

Verdict: broken
Why: return has copied err before the defer changes it
Sure: 80%

## 4. Row and number

A visitor types a seat, such as "C12". The rows are A to T and the seats 1 to 99. Any
other text must give an error.

The reviewer: "`MustCompile` can panic, and we do not throw errors away."

```go
var seatPattern = regexp.MustCompile(`^[A-T][1-9][0-9]?$`)

func ParseSeat(text string) (row string, number int, err error) {
	if !seatPattern.MatchString(text) {
		return "", 0, fmt.Errorf("no such seat: %q", text)
	}
	number, _ = strconv.Atoi(text[1:])
	return text[:1], number, nil
}
```

Verdict: fine
Why: the pattern is a constant, and only one or two digits get to Atoi
Sure: 90%

## 5. A hall without a plan

`OpenPlan` reads the seating plan of a hall. A new hall has no file yet, and it should
start with the empty plan.

The reviewer: "Error texts start with a small letter and have no full stop."

```go
func readPlan(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Could not read the plan. Reason: %v", err)
	}
	return data, nil
}

func OpenPlan(path string) ([]byte, error) {
	data, err := readPlan(path)
	if errors.Is(err, fs.ErrNotExist) {
		return emptyPlan, nil
	}
	return data, err
}
```

Verdict: broken
Why: %v keeps only the text, so errors.Is cannot find ErrNotExist
Sure: 95%

## 6. The programme of the week

This makes the text for the notice in the foyer, one line for each film. There are never
more than thirty.

The reviewer: "Use range, and check the error of Fprintf."

```go
func Programme(films []Film) string {
	var b strings.Builder
	for i := 0; i < len(films); i++ {
		film := films[i]
		_, _ = fmt.Fprintf(&b, "%s  %s\n", film.Start, film.Title)
	}
	return b.String()
}
```

Verdict: fine
Why: writing to a strings.Builder never fails, and the loop visits every film
Sure: 90%

## 7. Reservations nobody picked up

At half past seven the desk releases every reservation that is marked as late. The
caller goes on with the result and does not use the old slice. On a rainy evening there
are a lot of them.

The reviewer: "Good that you use `slices`, but `r` is too short for a name."

```go
func ReleaseLate(reservations []Reservation) []Reservation {
	for i, r := range reservations {
		if r.Late {
			reservations = slices.Delete(reservations, i, i+1)
		}
	}
	return reservations
}
```

Verdict: broken
Why: Delete moves the next one to index i, and range goes on with i+1
Sure: 90%

## 8. Letters above the door

The sign above the door needs a space between the letters of a title, "D U N E". The
title comes from the distributor and is printed as it is in the programme. The cinema
shows films from all over Europe.

The reviewer: "`+=` in a loop is slow."

```go
func Spaced(title string) string {
	out := ""
	for i := 0; i < len(title); i++ {
		if i > 0 {
			out += " "
		}
		out += string(title[i])
	}
	return out
}
```

Verdict: broken
Why: title[i] is one byte, and an é has two
Sure: 90%

## 9. Tomorrow's bookings

The list of bookings goes to the same network drive as all other files. When the drive
is full, it may say so at `Close` and not before. The desk must get an error then.

The reviewer: "We do not name results, and a bare `return` is hard to follow."

```go
func WriteBookings(w io.WriteCloser, bookings []string) (err error) {
	defer func() {
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
	}()
	for _, booking := range bookings {
		if _, err = fmt.Fprintln(w, booking); err != nil {
			return
		}
	}
	return
}
```

Verdict: fine
Why: err is the result itself, so what the defer stores is what the caller gets
Sure: 85%

## 10. Cents for the bank

The till sends each ticket as JSON, with the price in euros as a number such as 8.70.
The bank wants the price in cents.

The reviewer: "Call the field `Price`, the type already says what it is."

```go
type Ticket struct {
	Film  string  `json:"film"`
	Euros float64 `json:"euros"`
}

func (t Ticket) Cents() int {
	return int(t.Euros * 100)
}
```

Verdict: broken
Why: 8.70 times 100 is a little less than 870, and int cuts it to 869
Sure: 85%

## 11. The best films first

The page of a festival shows its 40 films, those with the best rating first. It has to
open within a second. `s.rating` asks the server of a film magazine, which takes about
20 ms, and returns 0 if there is no answer.

The reviewer: "Two plain `if` statements are easier to read than `cmp.Or`."

```go
func (s *Site) ByRating(ctx context.Context, films []Film) []Film {
	sorted := slices.Clone(films)
	slices.SortFunc(sorted, func(a, b Film) int {
		return cmp.Or(
			cmp.Compare(s.rating(ctx, b), s.rating(ctx, a)),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return sorted
}
```

Verdict: broken
Why: the sort asks the other server twice for every comparison
Sure: 85%

## Next time
