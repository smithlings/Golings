// INC-2291, opened by on-call on Monday:
//
//	The webhook relay's memory climbs all weekend and a restart fixes it.
//	A goroutine dump from Sunday shows about 40,000 goroutines, most of
//	them in relay code. Customers also say that when two of their
//	endpoints are down, the delivery report names only one of them.
//	Partner endpoints are slow or dead all the time; that part is normal.
//
// Nobody knows which part is wrong. Read the code the way you would read
// a teammate's service: what does each goroutine wait for, and who is
// left waiting when Publish returns? Fill in PREDICT.md first.
//
// Done when:
//
//   - Publish, on a Relay holding Subscribers and a Secret, posts the Event to
//     every subscriber, signed in SignatureHeader.
//   - It returns once each one has answered or ctx is done.
//   - Its error joins one error per failed subscriber, each starting with its
//     URL.
//   - No goroutine that Publish started is still running shortly after it
//     returns.
package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Event is what an upstream system asks the relay to fan out.
type Event struct {
	ID   string          `json:"id"`
	Type string          `json:"type"`
	At   time.Time       `json:"at"`
	Data json.RawMessage `json:"data"`
}

// Relay posts events to every subscriber URL.
type Relay struct {
	Subscribers []string
	Secret      []byte       // signs each body, see sign
	Client      *http.Client // nil means http.DefaultClient
	Logger      *slog.Logger // nil means slog.Default()
}

func (r *Relay) client() *http.Client {
	if r.Client != nil {
		return r.Client
	}
	return http.DefaultClient
}

func (r *Relay) logger() *slog.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return slog.Default()
}

// Publish delivers ev to every subscriber at once.
func (r *Relay) Publish(ctx context.Context, ev Event) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("encode event %s: %w", ev.ID, err)
	}
	// One slot per subscriber: a send never waits for a reader, so every
	// goroutine can finish even if Publish stops reading.
	results := make(chan error, len(r.Subscribers))
	for _, url := range r.Subscribers {
		go func() {
			results <- r.deliver(ctx, url, body)
		}()
	}
	var errs []error
	for range r.Subscribers {
		if err := <-results; err != nil {
			r.logger().Warn("delivery failed", "event", ev.ID, "err", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
