# Triage: the food market

Ten pieces of the online shop of a food market with sixty stalls. They use packages from this
chapter: testify, go-cmp, errgroup, cobra and rate. All of them compile. For each piece
decide:

- **fine**: it does what the text above it asks for,
- **broken**: it does not, in a situation that the text describes or that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

What the text says about the packages is true. Some of these pieces are fine, and some of
the fine ones look wrong. Give yourself about a minute each and do not run the code. Write
the verdict, then why, then how sure you are, from 50% (a coin toss) to 100%. The percent
sign locks your answer, and the runner explains that case before you go on to the next.

## 1. Orders for the stalls

At six in the morning every stall gets its orders by mail. The mail address of the baker is
wrong quite often, and that must not keep the other stalls from getting theirs. Whoever
calls `SendOrders` writes the error to the log. One stall in it is enough for a start.

```go
func (m *Market) SendOrders(ctx context.Context) error {
	var g errgroup.Group
	for _, stall := range m.stalls {
		g.Go(func() error {
			if err := m.mail(ctx, stall, m.ordersFor(stall)); err != nil {
				return fmt.Errorf("orders for %s: %w", stall, err)
			}
			return nil
		})
	}
	return g.Wait()
}
```

Verdict: fine
Why: a group without a context cancels nobody, and Wait waits for all
Sure: 80%

## 2. A stall without offers

The market sends each `Stall` as JSON to an app on the phones of its customers. In winter,
some stalls have nothing to offer. The app has to show them too, and this is the test for
that. `loadStall` reads the stall from the database.

```go
type Stall struct {
	Name   string   `json:"name"`
	Offers []string `json:"offers"`
}

func TestStallWithoutOffers(t *testing.T) {
	got := loadStall(t, "Strawberries")
	want := Stall{Name: "Strawberries", Offers: []string{}}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("stall mismatch (-want +got):\n%s", diff)
	}
}
```

Verdict: depends
Why: can the app show null, which a nil slice becomes in JSON?
Sure: 65%

## 3. Is there such a street?

While a customer types an address, the page asks this handler whether the street exists. The
handler asks a service on the internet. That service takes ten questions a second from the
market, and blocks it for an hour if there are more. On Saturdays a hundred customers type
at the same time.

```go
func (m *Market) CheckStreet(w http.ResponseWriter, r *http.Request) {
	limiter := rate.NewLimiter(10, 1) // ten a second, one at a time
	if err := limiter.Wait(r.Context()); err != nil {
		http.Error(w, "Please try again.", http.StatusServiceUnavailable)
		return
	}
	known, err := m.streets.Known(r.Context(), r.FormValue("street"))
	if err != nil {
		slog.Error("check street", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, known)
}
```

Verdict: broken
Why: each request makes a limiter of its own, and a new one lets the first through
Sure: 80%

## 4. What is in the basket?

The app shows the allergens of a basket as a row of small pictures. Each one must be there
once, and their order does not matter. `assert.ElementsMatch` wants the same elements in both
lists, each as often as in the other, in any order.

```go
func Allergens(basket []Article) []string {
	seen := map[string]bool{}
	for _, a := range basket {
		for _, allergen := range a.Allergens {
			seen[allergen] = true
		}
	}
	return slices.Collect(maps.Keys(seen))
}

func TestAllergens(t *testing.T) {
	got := Allergens([]Article{
		{Name: "pesto", Allergens: []string{"nuts", "milk"}},
		{Name: "gouda", Allergens: []string{"milk"}},
	})
	assert.ElementsMatch(t, []string{"milk", "nuts"}, got)
}
```

Verdict: fine
Why: the order is random, and neither the app nor the test looks at it
Sure: 85%

## 5. Fresh photos

Before the market opens, this loads the prices and a new photo of each stall. The photos are
large, so only four may load at a time. The prices are small and start right away. The
documentation of `SetLimit` says: "The limit must not be modified while any goroutines in the
group are active."

```go
func (m *Market) Refresh(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return m.loadPrices(ctx) })

	g.SetLimit(4) // from here on: the photos
	for _, stall := range m.stalls {
		g.Go(func() error { return m.loadPhoto(ctx, stall) })
	}
	return g.Wait()
}
```

Verdict: broken
Why: the prices are still loading when the limit is set
Sure: 85%

## 6. Your order is ready

Customers get a text message when their order is packed. The company that delivers the
messages takes five a second from the market, and throws the rest away without a word. No
message may get lost. The program calls `NewTexter` once, when it starts, and nothing else
in it sends messages.

```go
type Texter struct {
	limiter *rate.Limiter
	send    func(ctx context.Context, phone, text string) error
}

func NewTexter(send func(ctx context.Context, phone, text string) error) *Texter {
	return &Texter{limiter: rate.NewLimiter(5, 1), send: send}
}

func (t *Texter) Text(ctx context.Context, phone, text string) error {
	if err := t.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("text to %s: %w", phone, err)
	}
	return t.send(ctx, phone, text)
}
```

Verdict: depends
Why: does the market run this program once, or on several servers?
Sure: 60%

## 7. Orders by chat

The people at the stalls order more goods in a chat. The program calls `NewBot` once, and then
the function that it returns for each message, one after the other. A message looks like
`order eggs` or `order --urgent eggs`. An urgent order comes by taxi, which the stall pays.

```go
func NewBot(orders io.Writer) func(message string) error {
	var urgent bool
	order := &cobra.Command{
		Use:  "order ARTICLE",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(orders, "%s, urgent: %t\n", args[0], urgent)
			return err
		},
	}
	order.Flags().BoolVar(&urgent, "urgent", false, "send it by taxi")
	bot := &cobra.Command{Use: "bot", SilenceUsage: true}
	bot.AddCommand(order)

	return func(message string) error {
		bot.SetArgs(strings.Fields(message))
		return bot.Execute()
	}
}
```

Verdict: broken
Why: urgent lives as long as the bot, so one urgent order makes the next ones urgent
Sure: 60%

## 8. Too many searches

A search looks through the offers of all stalls and is a lot of work. The program can do about
twenty a second, and a short burst does no harm. With many more it gets slow for everybody,
so it should tell the others at once to try again. `m.searches` is made with `rate.NewLimiter(20, 20)` when the program starts.

```go
func (m *Market) Search(w http.ResponseWriter, r *http.Request) {
	if !m.searches.Allow() {
		http.Error(w, "Many people are searching. Please try again.", http.StatusTooManyRequests)
		return
	}
	offers, err := m.find(r.Context(), r.FormValue("q"))
	if err != nil {
		slog.Error("search", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	m.draw(w, "offers.html", offers)
}
```

Verdict: fine
Why: Allow answers at once, and all requests share one limiter
Sure: 85%

## 9. How many offers?

The offers are in groups, and a group can have smaller groups: food, then cheese, then goat's
cheese. This counts all offers, with four pages loading at a time. When four functions of a
group with a limit of four are at work, `g.Go` waits until one of them has returned.

```go
func (m *Market) CountOffers(ctx context.Context) (int64, error) {
	var total atomic.Int64
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	var visit func(name string) error
	visit = func(name string) error {
		page, err := m.page(ctx, name)
		if err != nil {
			return err
		}
		total.Add(int64(len(page.Offers)))
		for _, sub := range page.Groups {
			g.Go(func() error { return visit(sub) })
		}
		return nil
	}
	g.Go(func() error { return visit("all") })
	err := g.Wait()
	return total.Load(), err
}
```

Verdict: broken
Why: four visits can all stand in g.Go and wait for a fifth place
Sure: 55%

## 10. While the order is on its way

This test places an order in a goroutine, as the page does. If `Place` returns an error, the
developers want to read that error a few seconds after they started the test. `require` calls
`t.FailNow`, and that ends the goroutine from which it is called.

```go
func TestPlaceOrder(t *testing.T) {
	shop := startShop(t)
	orders := make(chan Order)
	go func() {
		order, err := shop.Place("six eggs")
		require.NoError(t, err)
		orders <- order
	}()

	order := <-orders
	assert.Equal(t, "six eggs", order.Article)
	assert.False(t, order.Paid)
}
```

Verdict: broken
Why: after the error nobody sends, and the test waits on the channel
Sure: 75%

## Next time
Of everything that a package gives me, ask how long it lives and who shares it.
