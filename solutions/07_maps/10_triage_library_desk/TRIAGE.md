# Triage: the library desk

Ten pieces of code from the program at the desk of a town library. For each one
decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. The title on the poster

The map counts the loans of each title this month. The library prints one poster
for each of its two entrances, and calls this once per poster. Both posters should
name the same title, and in a small library ties are common.

```go
func MostLoaned(loans map[string]int) string {
	best := ""
	for title, n := range loans {
		if best == "" || n > loans[best] {
			best = title
		}
	}
	return best
}
```

Verdict: broken
Why: with a tie the winner is whichever title the range meets first
Sure: 90%

## 2. What each reader has at home

The desk looks up one reader and shows their titles, oldest loan first. The slice
holds the loans in the order they were made.

```go
type Loan struct {
	Reader, Title string
}

func ByReader(loans []Loan) map[string][]string {
	titles := make(map[string][]string)
	for _, loan := range loans {
		titles[loan.Reader] = append(titles[loan.Reader], loan.Title)
	}
	return titles
}
```

Verdict: fine
Why: a missing reader reads as a nil slice, and append makes a new one
Sure: 90%

## 3. Renewing a loan

The key is the barcode of the book. A loan can be renewed three times, and after
that the desk has to refuse.

```go
type Loan struct {
	Title    string
	Renewals int
}

func Renew(loans map[string]Loan, barcode string) error {
	loan, ok := loans[barcode]
	if !ok {
		return fmt.Errorf("renew %s: not on loan", barcode)
	}
	if loan.Renewals >= 3 {
		return fmt.Errorf("renew %s: already renewed three times", barcode)
	}
	loan.Renewals++
	return nil
}
```

Verdict: broken
Why: loan is a copy and is never stored back in the map
Sure: 90%

## 4. Who opens on Mondays

The plan lists who is at the desk on each day, and the first name opens the doors.
Every day has at least one name. From January, Ines opens on Mondays. This year's
plan is still in use until then.

```go
func NextYear(plan map[string][]string) map[string][]string {
	next := maps.Clone(plan)
	next["Monday"][0] = "Ines"
	return next
}
```

Verdict: broken
Why: Clone copies the map but both maps hold the same slices
Sure: 90%

## 5. The fee for a late day

Fees are in cents. A branch can set special fees, such as 0 for picture books. Most
branches have none and pass nil.

```go
func LateFee(special map[string]int, kind string) int {
	if fee, ok := special[kind]; ok {
		return fee
	}
	return 25
}
```

Verdict: fine
Why: reading a nil map finds nothing, and ok keeps the real 0
Sure: 90%

## 6. Who is calling?

The staff list maps each name to a phone extension, and nobody shares a phone. The
telephone at the desk shows an extension, and this turns the list around to find the
name.

```go
func ByExtension(staff map[string]string) map[string]string {
	names := make(map[string]string, len(staff))
	for name, extension := range staff {
		names[extension] = name
	}
	return names
}
```

Verdict: fine
Why: every extension is there once, so no name overwrites another
Sure: 90%

## 7. The waiting list

The program calls `OpenBranch` once for each branch when it starts. After that,
readers join the waiting list for a title.

```go
type Branch struct {
	Name    string
	waiting map[string][]string
}

func OpenBranch(name string) *Branch {
	return &Branch{Name: name}
}

func (b *Branch) Position(title string) int {
	return len(b.waiting[title]) + 1
}

func (b *Branch) Join(title, reader string) {
	b.waiting[title] = append(b.waiting[title], reader)
}
```

Verdict: broken
Why: nobody makes the map, so the first Join panics
Sure: 90%

## 8. The number on the poster

The map counts the loans of each title this month. A poster at each of the two
entrances says how often the most loaned title went out, and this runs once per
poster. Ties are common, and every count in the map is at least 1.

```go
func MostLoans(loans map[string]int) int {
	best := 0
	for _, n := range loans {
		if n > best {
			best = n
		}
	}
	return best
}
```

Verdict: fine
Why: the largest number is the same in whatever order they come
Sure: 90%

## 9. How many books may I take?

A reader may have ten books at home. The desk can enter another limit for one
reader, and enters 0 for somebody who may not borrow until a lost book is paid for.

```go
func Limit(limits map[string]int, reader string) int {
	limit := limits[reader]
	if limit == 0 {
		return 10
	}
	return limit
}
```

Verdict: broken
Why: a limit of 0 that was entered looks like no entry
Sure: 90%

## 10. The fourth renewal

Readers can renew a loan three times, and the desk has to refuse the fourth. The map
holds every loan of the library under the barcode of the book.

```go
type Loan struct {
	Title    string
	Renewals int
}

func (l *Loan) Renew() error {
	if l.Renewals >= 3 {
		return fmt.Errorf("%s: already renewed three times", l.Title)
	}
	l.Renewals++
	return nil
}

func RenewAtDesk(loans map[string]Loan, barcode string) error {
	loan, ok := loans[barcode]
	if !ok {
		return fmt.Errorf("%s: not on loan", barcode)
	}
	return loan.Renew()
}
```

Verdict: broken
Why: the pointer points at the local copy, and the map keeps the old loan
Sure: 90%

## Next time
