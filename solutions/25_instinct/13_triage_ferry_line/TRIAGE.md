# Triage: the ferry line

Ten pieces of code from a company that runs four ferries between the mainland and a few
islands. They come from all over the program and have nothing in common. For each one
decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input, timing or an amount of data that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Before you write broken, check that the failure is certain. Either the code fails every
time, or a sentence above it says that the failing case turns up. If you can point to
neither, ask what you would have to know. That is the fact behind "depends".

Some of these are fine, and some of the fine ones look wrong. Give yourself about a
minute each and do not run the code. Write the verdict, then why, then how sure you are,
from 50% (a coin toss) to 100%. The percent sign locks your answer, and the runner
explains that case before you go on to the next.

## 1. Three more, please

The website asks `CanBook` before it sells tickets. In summer the office adds bookings
by hand until a ferry has up to ten more than it has seats, because some people never
come. The website must not sell anything for such a crossing.

```go
type Crossing struct {
	Seats  uint
	Booked uint
}

func (c Crossing) CanBook(people uint) bool {
	return c.Seats-c.Booked >= people
}
```

Verdict: broken
Why: more bookings than seats wrap around to a huge unsigned number
Sure: 90%

## 2. The weight of all lorries

Every lorry has a slip, a small file with its weight in kilograms. At the end of the
year this adds up all 20,000 of them. A slip that cannot be read must give an error.
`fmt.Fscan` reads the next number from a file into a variable.

```go
func TotalWeight(slips []string) (int, error) {
	total := 0
	for _, slip := range slips {
		err := func() error {
			f, err := os.Open(slip)
			if err != nil {
				return err
			}
			defer f.Close()
			var kilos int
			if _, err := fmt.Fscan(f, &kilos); err != nil {
				return fmt.Errorf("%s: %w", slip, err)
			}
			total += kilos
			return nil
		}()
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}
```

Verdict: fine
Why: the defer belongs to the inner function, which ends in every turn
Sure: 90%

## 3. A timetable to print

The website offers the timetable of each island as a PDF file from the folder `dir`. The
folder next to it holds the invoices of the company, also as PDF files.

```go
func Timetable(dir, island string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(dir, island+".pdf"))
	if err != nil {
		return nil, fmt.Errorf("timetable of %s: %w", island, err)
	}
	return data, nil
}
```

Verdict: depends
Why: can a visitor choose the text in island, or does the program?
Sure: 85%

## 4. Who is on board?

Before a ferry leaves, the crew opens the list of its passengers, up to 900 of them. The
database is in the office on the mainland, and each query takes 40 ms over the radio
link. `s.Passenger` runs one query. The crew can wait three seconds.

```go
func (s *Store) BoardingList(ctx context.Context, tickets []Ticket) ([]string, error) {
	lines := make([]string, 0, len(tickets))
	for _, t := range tickets {
		p, err := s.Passenger(ctx, t.PassengerID)
		if err != nil {
			return nil, fmt.Errorf("ticket %s: %w", t.Code, err)
		}
		lines = append(lines, t.Code+" "+p.Name)
	}
	return lines, nil
}
```

Verdict: broken
Why: 900 queries of 40 ms are 36 seconds
Sure: 90%

## 5. One point for every euro

The card company calls this when a payment has arrived. If it gets no answer within five
seconds, it calls a second time for the same payment. That happens a few times a week.
Customers get one point for each euro they paid.

```go
func (s *Store) Paid(ctx context.Context, customer string, euros int) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE customers SET points = points + ? WHERE id = ?", euros, customer)
	if err != nil {
		return fmt.Errorf("points for %s: %w", customer, err)
	}
	return nil
}
```

Verdict: broken
Why: the second call for the same payment adds the points once more
Sure: 90%

## 6. The card behind the windscreen

Every car gets a card with its number plate, so that the crew can find it on the car
deck. The printer has room for eight characters, and eight are enough to find a car. The
driver types the plate when booking, exactly as it is on the car.

```go
func PlateCard(plate string) string {
	if len(plate) > 8 {
		plate = plate[:8]
	}
	return plate
}
```

Verdict: depends
Why: are there plates with a letter such as Ö, which takes two bytes?
Sure: 80%

## 7. Where are our ferries?

A screen in the harbour shows where the four ferries are, and it is refreshed once a
minute. `s.Position` runs one query, and each query takes 40 ms over the radio link.

```go
func (s *Store) Positions(ctx context.Context, ferries [4]string) (map[string]string, error) {
	places := make(map[string]string)
	for _, ferry := range ferries {
		place, err := s.Position(ctx, ferry)
		if err != nil {
			return nil, fmt.Errorf("position of %s: %w", ferry, err)
		}
		places[ferry] = place
	}
	return places, nil
}
```

Verdict: fine
Why: four queries take 160 ms, and there will never be 900 ferries
Sure: 90%

## 8. A better name for the delay

Up to the last version the JSON field for `MinutesLate` was called `delay`. The program
on our server that builds the pages of the website reads this answer. Its code is
changed in the same commit and goes live together with the server.

```go
type Departure struct {
	Ferry       string `json:"ferry"`
	Leaves      string `json:"leaves"`
	MinutesLate int    `json:"minutes_late"`
}

func (s *Server) departures(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.today()); err != nil {
		slog.Error("departures", "err", err)
	}
}
```

Verdict: depends
Why: does anybody else read this answer, such as an app on a phone?
Sure: 85%

## 9. Your ticket is paid

The payment company of the online shop calls this for a ticket that exists. When it is
not sure that we got the message, it calls once more for the same ticket. A paid ticket
never becomes unpaid.

```go
func (s *Store) TicketPaid(ctx context.Context, code string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE tickets SET paid = TRUE WHERE code = ?", code)
	if err != nil {
		return fmt.Errorf("ticket %s: %w", code, err)
	}
	return nil
}
```

Verdict: fine
Why: doing it twice leaves the ticket as it was after the first time
Sure: 95%

## 10. How high are the waves?

The program asks a weather service every ten seconds, all year round. Each night the
service is closed for a few hours and answers 503 with a page of text. By day and by
night it answers within a second, so `c.http` is a plain `&http.Client{}` without a
timeout. `ctx` lasts as long as the program, and `harbour` is one of three fixed names.

```go
func (c *Client) Waves(ctx context.Context, harbour string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.url+"/waves/"+harbour, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("waves at %s: %s", harbour, resp.Status)
	}
	defer resp.Body.Close()
	var waves struct{ Metres float64 }
	if err := json.NewDecoder(resp.Body).Decode(&waves); err != nil {
		return 0, fmt.Errorf("waves at %s: %w", harbour, err)
	}
	return waves.Metres, nil
}
```

Verdict: broken
Why: with a 503 it returns above the defer, and the body stays open
Sure: 85%

## Next time
