// A bakery sends its orders for flour to the mill with the code below. In
// spring the mill moved its order system to a new address, and the old address
// now answers with a redirect. A client follows redirects by itself, so nobody
// at the bakery had to change anything. The program reports every order as sent,
// and since the move the mill has not received a single one.
//
// Five answers send a client to another address: 301, 302, 303, 307 and 308. They
// do not mean the same, and the mill uses all of them. An order that it takes is
// answered with 200.
//
// Ask yourself: Which request does the new address get to see?
//
// Done when: Submit posts the Order as JSON to url, with the Content-Type
// application/json, and
//
//   - returns nil when the mill has taken the order, and only then.
//   - after a 307 or a 308, the order arrives at the new address.
//   - after a 301, a 302 or a 303, it returns an error that wraps ErrMoved and contains
//     the new address in full, with the host, so that somebody can check it and
//     enter it. That is the address in this answer, even if nobody listens there yet
//     or it points on to another one.
//   - for any other answer than 200, it returns an error that mentions the status.
//     A redirect that names no address is such an answer.
//   - it gives up when ten redirects in a row lead nowhere, as an http.Client does
//     by itself.
//   - what is set on client also counts for an order: Transport, Jar, Timeout, and a
//     CheckRedirect that refuses to go to the next address. With such a CheckRedirect,
//     a 301, a 302 or a 303 still gives ErrMoved.
//   - client stays as it is, also while Submit runs. Other parts of the program use it
//     at the same time.
package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Order is what the bakery needs for one day.
type Order struct {
	Day   string `json:"day"`
	Sacks int    `json:"sacks"`
}

// ErrMoved means that the mill has a new address and did not take the order.
var ErrMoved = errors.New("the address has moved")

// Submit sends o to the mill at url.
func Submit(ctx context.Context, client *http.Client, url string, o Order) error {
	payload, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	careful := *client // a copy, with the same connections
	careful.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		return keepPost(client, next, via)
	}
	resp, err := careful.Do(req)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther:
		to, err := resp.Location()
		if err != nil {
			return fmt.Errorf("submit order: %s: %w", resp.Status, err)
		}
		return fmt.Errorf("submit order: %w to %s", ErrMoved, to)
	default:
		return fmt.Errorf("submit order: %s", resp.Status)
	}
}

// keepPost follows a redirect only if the next request is still a POST. Then it asks
// the client's own CheckRedirect. If there is none, the limit is the one that
// net/http has in that case.
func keepPost(client *http.Client, next *http.Request, via []*http.Request) error {
	if next.Method != http.MethodPost {
		return http.ErrUseLastResponse
	}
	if client.CheckRedirect != nil {
		return client.CheckRedirect(next, via)
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	return nil
}
