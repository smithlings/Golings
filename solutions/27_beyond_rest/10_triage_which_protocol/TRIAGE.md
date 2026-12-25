# Triage: which way to talk?

Ten decisions about how two programs talk to each other. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for something that will happen,
- **depends**: a fact that is not given here decides it. Name that fact.

Not every verdict has to occur.

A fine one is a good choice for its situation. It does not have to be the only one. Give
yourself about a minute each and do not run the code. Write the verdict, then why, then
how sure you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. A faster parcel service

For five years, `GET /parcels/B-204` has answered with JSON. Some 300 online shops use it,
and most of them call it from their pages in the browser. The new server knows the same
parcels and answers in half the time. Tonight it takes over the old one's address.

```go
func Serve(l net.Listener, desk *parcels.Desk) error {
	server := grpc.NewServer()
	parcels.RegisterParcelsServer(server, desk)
	return server.Serve(l)
}
```

Verdict: broken
Why: 300 shops send HTTP with JSON, and this server understands only gRPC
Sure: 90%

## 2. The first screen of the museum app

The app shows 40 works, each with the name of its artist. The API has `GET /works` and
`GET /artists/{id}`, and `get` sends one request. On a phone in the street, each takes
about 0.2 seconds. The first screen should be there within a second. A colleague says:
"An app like this needs GraphQL."

```go
func (a *App) FirstScreen(ctx context.Context) ([]Row, error) {
	works, err := get[[]Work](ctx, a, "/works")
	if err != nil {
		return nil, err
	}
	var rows []Row
	for _, w := range works {
		artist, err := get[Artist](ctx, a, "/artists/"+w.ArtistID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, Row{w.Title, artist.Name})
	}
	return rows, nil
}
```

Verdict: broken
Why: 41 requests, one after the other, are 8 seconds
Sure: 90%

## 3. The opening hours

The hours of a swimming pool change a few times a year, and 20,000 people a day look at
them. The site runs as three copies, and a proxy in front of them keeps answers for as
long as they allow. Each copy reads the hours from the database once a minute and puts
them into `hours`. A change has to be visible to everybody within ten minutes.

```go
var hours atomic.Pointer[[]byte] // JSON

func Hours(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=240")
	w.Write(*hours.Load())
}
```

Verdict: fine
Why: one minute in the copy, four in the proxy and four in the browser are less than ten
Sure: 90%

## 4. A ticket for every payment

A payment service calls this address once a payment is through. Its manual says: "If we get
no answer within 10 seconds, or one that is not 2xx, we send the same message again, up to
20 times." The printer needs 2 seconds for a ticket, and up to a minute when many people
buy at once. Every order must get one ticket.

```go
func (s *Shop) Paid(w http.ResponseWriter, r *http.Request) {
	var p Payment
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "not a payment", http.StatusBadRequest)
		return
	}
	if err := s.print(context.WithoutCancel(r.Context()), p.Order); err != nil {
		http.Error(w, "the printer is broken", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
```

Verdict: broken
Why: a slow printer means no answer in 10 seconds, so the message comes again and prints again
Sure: 90%

## 5. The village chat

A few hundred people, a few messages a minute, one server. A page sends a message with
`POST /messages` and listens with `new EventSource("/live")`. Each time that connection
opens, the page also loads the last 50 messages, and it shows none twice. A colleague
says: "A chat goes both ways, so it needs a WebSocket."

```go
func (c *Chat) Live(w http.ResponseWriter, r *http.Request) {
	messages, stop := c.subscribe()
	defer stop()
	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	for out.Flush() == nil {
		select {
		case m := <-messages: // JSON, so it has no line breaks
			fmt.Fprintf(w, "data: %s\n\n", m)
		case <-r.Context().Done():
			return
		}
	}
}
```

Verdict: fine
Why: messages go up as POST and down as events, and the handler ends when the page leaves
Sure: 90%

## 6. Where is my parcel?

The shop's web server asks the depot, a service of the same team in the same data centre. The
two are built from one repository. No page may take longer than 3 seconds. You have
heard that the depot sometimes hangs.

```go
func (s *Shop) Track() http.Handler {
	track := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		number := r.PathValue("number")
		reply, err := s.depot.Locate(r.Context(), &parcels.LocateRequest{Number: number})
		if err != nil {
			http.Error(w, "the depot does not answer", http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, "%s, %d days left", reply.GetCity(), reply.GetDaysLeft())
	})
	return http.TimeoutHandler(track, 2*time.Second, "the depot is slow")
}
```

Verdict: fine
Why: TimeoutHandler ends r.Context() after 2 seconds, and gRPC takes that limit along
Sure: 90%

## 7. The invoice after the order

The mail server sometimes needs 20 seconds, and nobody should wait for that. Every order
must get its invoice. A new version goes live several times a day: the old program gets a
signal, calls `Shutdown`, which waits for open requests, and ends.

```go
func (s *Shop) Order(w http.ResponseWriter, r *http.Request) {
	order, err := s.save(r)
	if err != nil {
		http.Error(w, "the order was not saved", http.StatusInternalServerError)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := s.sendInvoice(ctx, order); err != nil {
			slog.Error("invoice not sent", "order", order, "error", err)
		}
	}()
	w.WriteHeader(http.StatusCreated)
}
```

Verdict: broken
Why: the goroutine is gone when the program ends, and nobody knows that an invoice is missing
Sure: 90%

## 8. A catalogue for everybody

A library opens its catalogue to the world, without a key or a login. Every list that a
query names costs one question to the database, which can take some thousand a second. No
request may be longer than 1,000 bytes. A colleague says: "I would rather have one REST
address for each page."

```go
const schema = `
	type Query  { author(id: Int!): Author }
	type Author { name: String!  books: [Book!]! }
	type Book   { title: String! authors: [Author!]! }
`

func Handler(c *Catalogue) http.Handler {
	h := &relay.Handler{Schema: graphql.MustParseSchema(schema, &query{c})}
	return http.MaxBytesHandler(h, 1000)
}
```

Verdict: broken
Why: books of authors of books can go on for ever, and each level multiplies the questions
Sure: 90%

## 9. The new till

The bakery's contract has a new field: `int64 price_cents = 5`. Until now there was only
`string price = 3`, and new servers fill both. This till is in the shops from Monday. Their
servers get the new version one after the other, until the end of the month. A colleague
says: "Never put an amount of money into a float64."

```go
func PriceLine(ctx context.Context, server bakery.BakeryClient, bread string, count int32) (string, error) {
	reply, err := server.Order(ctx, &bakery.OrderRequest{Product: bread, Count: count})
	if err != nil {
		return "", err
	}
	if reply.GetPriceCents() == 0 {
		return "Free today!", nil
	}
	return fmt.Sprintf("%.2f euros", float64(reply.GetPriceCents())/100), nil
}
```

Verdict: broken
Why: an old server does not send price_cents, and the till reads 0 as free
Sure: 90%

## 10. Is the report finished?

Every night a server works on a report for some hours. A small program on twelve desks
waits for it and then rings a bell. `finished` sends a GET with a time limit of 5 seconds
and changes nothing on the server. Half a minute sooner or later does not matter to
anybody. A colleague wants to replace this with a stream.

```go
func Wait(ctx context.Context, c *http.Client, url string) error {
	for {
		done, err := finished(ctx, c, url)
		if done {
			return nil
		}
		if err != nil {
			slog.Warn("report: asking again in 30 seconds", "error", err)
		}
		select {
		case <-time.After(30 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
```

Verdict: fine
Why: twelve small requests in half a minute, and asking twice changes nothing
Sure: 90%

## Next time
