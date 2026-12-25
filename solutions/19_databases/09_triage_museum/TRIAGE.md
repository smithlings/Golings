# Triage: the museum

Ten pieces of the program that runs a small museum: tickets, members, tours and
labels. Everything is in one SQL database. `s.db` is a `*sql.DB`. For each piece
decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for data or requests that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Takings of the day

The office opens a page with the takings of each day of the week. The museum is
closed on Mondays, and the page should show 0 for them. `cents` is never NULL.

```go
func (s *Store) Takings(ctx context.Context, day string) (int64, error) {
	var cents int64
	err := s.db.QueryRowContext(ctx, "SELECT SUM(cents) FROM sales WHERE day = ?", day).Scan(&cents)
	if err != nil {
		return 0, fmt.Errorf("takings on %s: %w", day, err)
	}
	return cents, nil
}
```

Verdict: broken
Why: without rows SUM gives NULL, and NULL cannot be scanned into an int64
Sure: 85%

## 2. Members in order

`sort` comes from the address of the page, such as `?sort=city`. Anything unknown
should sort by name. `s.members` runs the query it is given.

```go
func (s *Store) Sorted(ctx context.Context, sort string) ([]Member, error) {
	columns := map[string]string{
		"name":   "name",
		"newest": "joined DESC, name",
		"city":   "city, name",
	}
	order, ok := columns[sort]
	if !ok {
		order = "name"
	}
	return s.members(ctx, "SELECT name, city FROM members ORDER BY "+order)
}
```

Verdict: fine
Why: only text written in this function can reach the query
Sure: 90%

## 3. Thank you for your gift

The payment service calls this for every donation. When it is unsure whether we got
the message it sends the same one again, with the same payment ID. The board in the
hall shows the sum of all donations. `ON CONFLICT DO NOTHING` skips a row that would
break a unique rule of the table.

```go
func (s *Store) Donation(ctx context.Context, paymentID string, cents int64) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO donations (payment_id, cents) VALUES (?, ?) ON CONFLICT DO NOTHING",
		paymentID, cents)
	if err != nil {
		return fmt.Errorf("donation %s: %w", paymentID, err)
	}
	return nil
}
```

Verdict: depends
Why: on whether the table has a unique constraint on payment_id
Sure: 85%

## 4. Welcome back

A reader at the door scans the member's card and shows the text it gets. For an
error it shows "out of order". Old and foreign cards are scanned every day, and for
them it should show the text about the desk. `s.memberName` reads one row with
`QueryRowContext` and `Scan`. When that fails, it adds the number of the card to the
error.

```go
func (s *Store) Greeting(ctx context.Context, card string) (string, error) {
	name, err := s.memberName(ctx, card)
	if errors.Is(err, sql.ErrNoRows) {
		return "We do not know this card. Please ask at the desk.", nil
	}
	if err != nil {
		return "", err
	}
	return "Welcome, " + name, nil
}
```

Verdict: depends
Why: on whether memberName adds the number with %w, or with %v
Sure: 80%

## 5. Print these labels

Staff tick boxes on a page, and the browser sends `?id=3&id=8`. The handler passes
these values on in `ids` without looking at them. `s.texts` runs a query and returns
its only column.

```go
func (s *Store) Labels(ctx context.Context, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	list := strings.Join(ids, ", ")
	return s.texts(ctx, "SELECT title FROM objects WHERE id IN ("+list+") ORDER BY id")
}
```

Verdict: broken
Why: the ids are text from outside and go into the SQL as they are
Sure: 95%

## 6. A place on the tour

Two desks and the website sell places on the same tours. A tour must never be
overbooked. `people` is between 1 and 10, which the caller has checked.

```go
func (s *Store) Reserve(ctx context.Context, tour int64, people int) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE tours SET places = places - ? WHERE id = ? AND places >= ?",
		people, tour, people)
	if err != nil {
		return false, fmt.Errorf("reserve tour %d: %w", tour, err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
```

Verdict: fine
Why: the check and the change are one statement, so nobody gets in between
Sure: 85%

## 7. Your membership ends soon

Once a month this list gets a letter. The database is in another building, and the
connection drops now and then. If that happens the job must fail, and somebody
starts it again.

```go
func (s *Store) Expiring(ctx context.Context, month string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT email FROM members WHERE until = ?", month)
	if err != nil {
		return nil, fmt.Errorf("members until %s: %w", month, err)
	}
	defer rows.Close()
	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, fmt.Errorf("members until %s: %w", month, err)
		}
		emails = append(emails, email)
	}
	return emails, nil
}
```

Verdict: broken
Why: Next also returns false after an error, and rows.Err is never asked
Sure: 85%

## 8. Today's tours

A job prints this sheet every night, when nothing else uses the database. There are
at most six tours a day, and each has exactly one guide. `ctx` has no deadline.

```go
type Tour struct {
	ID           int64
	Title, Guide string
}

func (s *Store) Today(ctx context.Context, day string) ([]Tour, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, title FROM tours WHERE day = ?", day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tours []Tour
	for rows.Next() {
		var t Tour
		if err := rows.Scan(&t.ID, &t.Title); err != nil {
			return nil, err
		}
		guide := s.db.QueryRowContext(ctx, "SELECT name FROM guides WHERE tour_id = ?", t.ID)
		if err := guide.Scan(&t.Guide); err != nil {
			return nil, fmt.Errorf("guide of tour %d: %w", t.ID, err)
		}
		tours = append(tours, t)
	}
	return tours, rows.Err()
}
```

Verdict: depends
Why: on the size of the pool: with one connection the inner query waits for ever
Sure: 75%

## 9. Who made this?

The artist of many objects is unknown. In the table that is NULL, or an empty text
in older rows. The label should then have only the title.

```go
func (s *Store) LabelText(ctx context.Context, id int64) (string, error) {
	var title string
	var artist sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT title, artist FROM objects WHERE id = ?", id).Scan(&title, &artist)
	if err != nil {
		return "", fmt.Errorf("label of object %d: %w", id, err)
	}
	return strings.TrimSpace(title + "\n" + artist.String), nil
}
```

Verdict: fine
Why: String is empty for NULL, and both cases should print the same
Sure: 80%

## 10. Ten visits for the price of eight

A pass holds a number of entries, and the table has `CHECK (entries >= 0)`. A visit
is recorded only if an entry was taken from the pass. Every card that gets this far
has a pass.

```go
func (s *Store) Enter(ctx context.Context, card string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = s.db.ExecContext(ctx, "INSERT INTO visits (card) VALUES (?)", card)
	if err != nil {
		return fmt.Errorf("record visit of %s: %w", card, err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE passes SET entries = entries - 1 WHERE card = ?", card)
	if err != nil {
		return fmt.Errorf("use pass %s: %w", card, err)
	}
	return tx.Commit()
}
```

Verdict: broken
Why: the insert goes through s.db and not tx, so it stays after a rollback
Sure: 85%

## Next time
