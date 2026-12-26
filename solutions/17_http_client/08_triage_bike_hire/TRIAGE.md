# Triage: the bike hire app

Ten pieces of code from the server behind a bike hire app. It gets most of what it
knows from other services, over HTTP. For each piece decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input or answers that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Bikes and docks

The station page needs two numbers from two services. `count` makes one request,
gives up after two seconds, and may be called from several goroutines at once. `id`
is a number from our own database.

```go
func Station(ctx context.Context, id string) (bikes, docks int, err error) {
	var bikesErr, docksErr error
	var wg sync.WaitGroup
	wg.Go(func() { bikes, bikesErr = count(ctx, "/bikes/at/"+id) })
	wg.Go(func() { docks, docksErr = count(ctx, "/docks/at/"+id) })
	wg.Wait()
	return bikes, docks, errors.Join(bikesErr, docksErr)
}
```

Verdict: fine
Why: each goroutine writes its own two variables and Wait comes before the read
Sure: 90%

## 2. Charge left in the battery

This runs for each of 4,000 electric bikes every five minutes. Some are parked in
cellars, and for those the lock service answers 504 with a short text. `c.http`
waits at most ten seconds for the headers of an answer and has no other limit. `ctx`
lives as long as the program.

```go
func (c *Client) Battery(ctx context.Context, bike string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/battery/"+bike, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("battery of bike %s: %s", bike, resp.Status)
	}
	defer resp.Body.Close()
	var b struct {
		Percent int `json:"percent"`
	}
	err = json.NewDecoder(resp.Body).Decode(&b)
	return b.Percent, err
}
```

Verdict: broken
Why: the return for a bad status comes before the defer, so that body stays open
Sure: 90%

## 3. Paying for the ride

`send` makes one request. It returns an error when no answer has arrived after two
seconds, and for any status that is not 2xx. The payment service books every charge
it receives. A rider pays once for each hire.

```go
func (c *Client) Charge(ctx context.Context, hire string, cents int) error {
	body := fmt.Sprintf(`{"hire": %q, "cents": %d}`, hire, cents)
	var err error
	for range 3 {
		if err = c.send(ctx, "POST", "/charges", body); err == nil {
			return nil
		}
	}
	return fmt.Errorf("charge for hire %s: %w", hire, err)
}
```

Verdict: broken
Why: when only the answer is lost, the next attempt charges the rider again
Sure: 90%

## 4. Where are these bikes?

`c.Location` makes one request to the lock service, which takes about 50 ms. A map
for the repair van calls `Locations` with all the bikes of a city district, usually
around 300. It has to open within a second.

```go
func (c *Client) Locations(ctx context.Context, bikes []string) (map[string]Location, error) {
	found := make(map[string]Location, len(bikes))
	for _, bike := range bikes {
		loc, err := c.Location(ctx, bike)
		if err != nil {
			return nil, err
		}
		found[bike] = loc
	}
	return found, nil
}
```

Verdict: broken
Why: 300 requests of 50 ms, one after the other, take 15 seconds
Sure: 85%

## 5. Take a raincoat

The app shows a small umbrella when rain is near. The handler that calls this gives
every call a context that ends after two seconds, and leaves the umbrella out when
it gets an error.

```go
func RainSoon(ctx context.Context, url string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("rain forecast: %s", resp.Status)
	}
	var f struct {
		Rain bool `json:"rain"`
	}
	err = json.NewDecoder(resp.Body).Decode(&f)
	return f.Rain, err
}
```

Verdict: fine
Why: the default client has no timeout, but the context ends the request and the read
Sure: 80%

## 6. The hire contract

`hire` is a number from our own database, such as `h-81`. The PDF has about 200 kB.
The caller saves it to disk and has `defer f.Close()` right after its error check.
`c.http` gives up after a minute.

```go
func (c *Client) Contract(ctx context.Context, hire string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/contracts/"+hire, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("contract %s: %s", hire, resp.Status)
	}
	return resp.Body, nil
}
```

Verdict: fine
Why: the caller reads the body and closes it, and the error path closes it here
Sure: 85%

## 7. Is there a bike for me?

`c.get` builds a request with `ctx` and sends it with `http.Client.Do`. The station
service always answers in JSON: `{"free": 3}` with status 200, or `{"error":
"maintenance until 6:00"}` with status 503. For 0 the app shows "no bikes here", and
for an error "please try again".

```go
func (c *Client) FreeBikes(ctx context.Context, station string) (int, error) {
	resp, err := c.get(ctx, "/stations/"+station)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var s struct {
		Free int `json:"free"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return 0, fmt.Errorf("station %s: %w", station, err)
	}
	return s.Free, nil
}
```

Verdict: broken
Why: the status is never checked, so maintenance is shown as an empty station
Sure: 85%

## 8. Yesterday's numbers

`send` makes one request. It returns an error when no answer has arrived after two
seconds, and for any status that is not 2xx. The archive keeps one report for each
day and replaces it with whatever is sent to that address. The numbers of a day that
is over do not change any more.

```go
func (c *Client) SendReport(ctx context.Context, day, report string) error {
	var err error
	for range 3 {
		if err = c.send(ctx, "PUT", "/reports/"+day, report); err == nil {
			return nil
		}
	}
	return fmt.Errorf("report for %s: %w", day, err)
}
```

Verdict: fine
Why: sending the same report to the same address twice leaves one report
Sure: 85%

## 9. The line on the map

A long trip has a GPS track of several megabytes. The caller reads the track line by
line, draws it and closes it.

```go
func (c *Client) Track(ctx context.Context, trip string) (io.ReadCloser, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/tracks/"+trip, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("track of trip %s: %s", trip, resp.Status)
	}
	return resp.Body, nil
}
```

Verdict: broken
Why: cancel runs when Track returns, before the caller has read the body
Sure: 80%

## 10. Stations near me

`typed` is what a rider writes into the search box, such as a street or a square.
`c.get` puts the server's address in front of the path, builds a request with `ctx`
and sends it with `http.Client.Do`.

```go
func (c *Client) FindStations(ctx context.Context, typed string) ([]string, error) {
	resp, err := c.get(ctx, "/stations?limit=20&near="+typed)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("find stations: %s", resp.Status)
	}
	var names []string
	err = json.NewDecoder(resp.Body).Decode(&names)
	return names, err
}
```

Verdict: broken
Why: a space or an & in the street name changes the address of the request
Sure: 90%

## Next time
