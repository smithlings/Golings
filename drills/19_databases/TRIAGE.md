# Drill: databases

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. The orders of the week

The office of a seed shop opens a page with all orders of the week, up to 3,000 in
spring. It has to open within a second. `s.Customer` is in a file that you have not
seen. It sends one query, which takes about 2 ms.

```go
func (s *Store) Lines(ctx context.Context, orders []Order) ([]string, error) {
	var lines []string
	for _, o := range orders {
		line, err := s.line(ctx, o)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (s *Store) line(ctx context.Context, o Order) (string, error) {
	c, err := s.Customer(ctx, o.CustomerID)
	if err != nil {
		return "", fmt.Errorf("order %d: %w", o.ID, err)
	}
	return fmt.Sprintf("%s: %d bags", c.Name, o.Bags), nil
}
```

## 2. Stop writing

An aquarium writes down the temperature of a tank. The program starts `go Record(...)`
when a tank is filled, and closes `stop` when it is emptied. Tanks are filled and
emptied every week.

```go
func Record(temps <-chan float64, stop <-chan struct{}, save func(float64)) {
	for {
		select {
		case t := <-temps:
			save(t)
		case <-stop:
			break
		}
	}
}
```

## 3. Four seasons

The page of a seed shop shows what to sow in each season. `s.SeedsFor` sends one query,
which takes about 5 ms. The page should be ready within 100 ms.

```go
func (s *Store) Calendar(ctx context.Context) ([]Page, error) {
	var pages []Page
	for _, season := range []string{"spring", "summer", "autumn", "winter"} {
		seeds, err := s.SeedsFor(ctx, season)
		if err != nil {
			return nil, err
		}
		pages = append(pages, Page{Season: season, Seeds: seeds})
	}
	return pages, nil
}
```

## 4. All prices at once

A seed shop prints its catalogue with 5,000 kinds of seed. The page should be ready
within two seconds. `s.Price` sends one query, which takes about 20 ms. The program has
called `db.SetMaxOpenConns(10)`, because the database allows no more.

```go
func (s *Store) Prices(ctx context.Context, ids []int) ([]int, error) {
	prices := make([]int, len(ids))
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() {
			prices[i], errs[i] = s.Price(ctx, id)
		})
	}
	wg.Wait()
	return prices, errors.Join(errs...)
}
```

## 5. The new catalogue

Once a year the office of a seed shop uploads the new catalogue with 3,000 lines. The
browser waits for the answer, and the proxy in front of the program gives up after ten
seconds. `s.Insert` sends one INSERT that is a transaction of its own. It takes about 10
ms, because the database waits for the disk each time.

```go
func (s *Store) Import(ctx context.Context, seeds []Seed) error {
	for i, seed := range seeds {
		if err := s.Insert(ctx, seed); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	return nil
}
```

## 6. What is left on the shelf?

Every night a seed shop compares its list of 20,000 kinds of seed with the shelves. That
may take a minute. `s.stockOf` sends one query with all the ids that it gets, at most
1,000 of them, and takes about 30 ms. `slices.Chunk` cuts a slice into parts of the
given length, and `maps.Copy` puts all entries of the second map into the first.

```go
func (s *Store) Stock(ctx context.Context, ids []int) (map[int]int, error) {
	stock := make(map[int]int, len(ids))
	for part := range slices.Chunk(ids, 500) {
		found, err := s.stockOf(ctx, part)
		if err != nil {
			return nil, err
		}
		maps.Copy(stock, found)
	}
	return stock, nil
}
```

## 7. Small pictures

The website of a photo lab shows small versions of the pictures. Many visitors look at
the same album at once. Making a small picture takes a second, so each one is kept.
`RLock` lets many readers in at once, and `Lock` only one goroutine.

```go
type Album struct {
	mu    sync.RWMutex
	small map[string][]byte
}

func (a *Album) Small(file string, shrink func(string) []byte) []byte {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if pic, ok := a.small[file]; ok {
		return pic
	}
	pic := shrink(file)
	a.small[file] = pic
	return pic
}
```

## 8. Counting the bags

Every evening somebody in a seed shop counts the bags of each kind of seed, and the
program stores the number. The shop is closed, and nothing else changes it. Sometimes
the connection breaks before the answer of the database arrives. Then nobody knows
whether the statement was carried out.

```go
func (s *Store) SetBags(ctx context.Context, id, bags int) error {
	var err error
	for range 3 {
		_, err = s.db.ExecContext(ctx, "UPDATE seeds SET bags = ? WHERE id = ?", bags, id)
		if err == nil {
			return nil
		}
	}
	return err
}
```

## 9. Over the counter

A seed shop keeps the number of bags of each kind in its database. The program calls
`Sell` once for every sale, and never sends one a second time. After it, the number has
to be the number of bags on the shelf. `ErrTooFew` is shown to the person at the till.

```go
func (s *Store) Sell(ctx context.Context, id, bags int) error {
	var left int
	row := s.db.QueryRowContext(ctx, "SELECT bags FROM seeds WHERE id = ?", id)
	if err := row.Scan(&left); err != nil {
		return fmt.Errorf("seed %d: %w", id, err)
	}
	if left < bags {
		return ErrTooFew
	}
	_, err := s.db.ExecContext(ctx, "UPDATE seeds SET bags = ? WHERE id = ?", left-bags, id)
	return err
}
```
