# Triage: the parcel module

The public Go package `parcel` books, prices and tracks parcels. Several hundred web
shops import it, and you cannot see their code. Version 1.4.0 is out. Here are ten
changes that somebody wants to release as 1.5.0. That is a minor version, so every
shop must be able to upgrade without touching its own code. In each case the first
block is what 1.4.0 has and the second is the change. Decide:

- **fine**: every shop still compiles and gets what it got before. New features are
  allowed,
- **broken**: a shop that uses the package as described stops compiling, or its
  program does something else from now on,
- **depends**: a fact that is not given here decides it. Name that fact.

What the text says about the shops is true. Some of these are fine, and some of the
fine ones look wrong. Give yourself about a minute each and do not run the code. Write
the verdict, then why, then how sure you are, from 50% (a coin toss) to 100%. The
percent sign locks your answer, and the runner explains that case before you go on to
the next.

## 1. Where did it happen?

`Track` returns a list of events, and shops use a type switch to pick out the kinds
they want to show. There are three kinds, all of them in this package, and all three
get the new method.

```go
type Event interface {
	Time() time.Time
	isEvent()
}
```

```go
type Event interface {
	Time() time.Time
	Place() string
	isEvent()
}
```

Verdict:
Why:
Sure:

## 2. Which unit is that?

Shops save quotes to files with `json.Marshal` and read them back with
`json.Unmarshal` a few days later. The new name tells people who open such a file
that the weight is in grams.

```go
type Quote struct {
	Carrier string `json:"carrier"`
	Weight  int    `json:"weight"`
	Cents   int    `json:"cents"`
}
```

```go
type Quote struct {
	Carrier string `json:"carrier"`
	Weight  int    `json:"weight_grams"`
	Cents   int    `json:"cents"`
}
```

Verdict:
Why:
Sure:

## 3. A limit for slow carriers

All calls to a carrier go through `http`. Shops write `parcel.Client{Key: key}`.
Booking a pallet can take a carrier a whole minute, and the shops wait for it.

```go
type Client struct {
	Key string
}

func (c Client) http() *http.Client {
	return &http.Client{}
}
```

```go
type Client struct {
	Key string
	// Timeout limits each call. Zero means ten seconds.
	Timeout time.Duration
}

func (c Client) http() *http.Client {
	return &http.Client{Timeout: cmp.Or(c.Timeout, 10*time.Second)}
}
```

Verdict:
Why:
Sure:

## 4. When the carrier is busy

`Book` orders the transport of a parcel, and every order has a reference of its own.
A busy carrier may accept an order and still answer too late. `post` returns
`errTimeout` then. As before, `ctx` limits the whole call.

```go
func (c *Client) Book(ctx context.Context, o Order) error {
	return c.post(ctx, "/orders", o)
}
```

```go
// Book tries up to three times if the carrier does not answer in time.
func (c *Client) Book(ctx context.Context, o Order) error {
	var err error
	for range 3 {
		err = c.post(ctx, "/orders", o)
		if !errors.Is(err, errTimeout) {
			return err
		}
	}
	return err
}
```

Verdict:
Why:
Sure:

## 5. The menu of carriers

Shops show the list in a menu. The documentation of `Carriers` says that the order may
change from one call to the next.

```go
func (c *Client) Carriers() []string {
	return slices.Collect(maps.Keys(c.prices))
}
```

```go
func (c *Client) Carriers() []string {
	return slices.Sorted(maps.Keys(c.prices))
}
```

Verdict:
Why:
Sure:

## 6. How heavy may it be?

The package comes with three carriers. Many shops also have a driver in their own
town. They write a type for him and pass it to `Register(c Carrier)`. The three
carriers in the package all get the new method.

```go
type Carrier interface {
	Name() string
	Price(grams int) (cents int, err error)
}
```

```go
type Carrier interface {
	Name() string
	Price(grams int) (cents int, err error)
	MaxGrams() int
}
```

Verdict:
Why:
Sure:

## 7. Asking twice

`Where` asks a carrier for the place of a parcel, which changes nothing there. Shops
write `parcel.Tracker{Key: key}`.

```go
type Tracker struct {
	Key string
}

func (t Tracker) Where(label string) (string, error) {
	return t.ask(label)
}
```

```go
type Tracker struct {
	Key string
	// Retries is how often a failed question is repeated. Zero means never.
	Retries int
}

func (t Tracker) Where(label string) (string, error) {
	place, err := t.ask(label)
	for n := 0; err != nil && n < t.Retries; n++ {
		place, err = t.ask(label)
	}
	return place, err
}
```

Verdict:
Why:
Sure:

## 8. A clearer field

Shops fill in a `Parcel` and also save it to files as JSON. Nobody could tell from the
name `Weight` that it is in grams. Files that were written with 1.4.0 must stay
readable.

```go
type Parcel struct {
	To     string `json:"to"`
	Weight int    `json:"weight"`
}
```

```go
type Parcel struct {
	To    string `json:"to"`
	Grams int    `json:"weight"`
}
```

Verdict:
Why:
Sure:

## 9. Unknown label

Shops check for `ErrNotFound` and show "unknown label" to the customer. No shop looks
at the text of an error. The new text is for the log.

```go
func (c *Client) Find(label string) (Parcel, error) {
	p, ok := c.parcels[label]
	if !ok {
		return Parcel{}, ErrNotFound
	}
	return p, nil
}
```

```go
func (c *Client) Find(label string) (Parcel, error) {
	p, ok := c.parcels[label]
	if !ok {
		return Parcel{}, fmt.Errorf("find %q: %w", label, ErrNotFound)
	}
	return p, nil
}
```

Verdict:
Why:
Sure:

## 10. The last digit

The last digit of a label is a check digit. Shops write `err = parcel.Check(label)`,
where `err` is a variable of type `error`, and go on if it is nil. With the change they
can read the digit that was expected without a type assertion.

```go
func Check(label string) error {
	if want := digit(label); label[len(label)-1] != want {
		return &DigitError{Want: want}
	}
	return nil
}
```

```go
func Check(label string) *DigitError {
	if want := digit(label); label[len(label)-1] != want {
		return &DigitError{Want: want}
	}
	return nil
}
```

Verdict:
Why:
Sure:

## Next time
