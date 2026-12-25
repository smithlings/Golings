// A screen in the laundry room of an apartment block shows which washing machines are
// free, and how much money is left on your card. Both come from the company that owns the
// machines. Its API puts every answer into the same wrapper, often called an envelope:
//
//	{"data": [...], "error": null, "meta": {"request_id": "req_81"}}
//	{"data": null, "error": {"code": "closed", "message": "Back at 6"}, "meta": {"request_id": "req_82"}}
//
// On Sunday the screen said that the house has no machines. In truth the company had
// sent an error, and the program did not look. On the telephone they asked for the
// request id, and nobody had it.
//
// machinesResponse knows the wrapper for one kind of data only, and prices and bookings
// come next. A generic struct, as in 11_generics/04, describes it once for all of them.
//
// Done when: Get asks for c.BaseURL+path and opens the wrapper. Machines on a Client uses
// it for /machines, and Card for an address such as /cards/7.
//
//   - Get returns the data as a T, for every type T, such as Card or []Machine. An
//     empty list, 0 and false are data too.
//   - If the company sent an error, Get returns an *APIError that errors.AsType finds,
//     with all four fields filled in. The status can be 200 even so, and the code and the
//     message can be empty. Its text has the code, the message and the request id.
//   - If there is no error, but data is missing or null, that is an error too. Its text
//     has the request id.
//   - An answer that is no JSON, such as the HTML page of a server in between, is an
//     error with the status in its text, such as 503. So is a wrapper without an error
//     whose status is not 200. Neither is an *APIError.
package laundry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Client talks to the company's API.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Machine is one washing machine.
type Machine struct {
	Number  int  `json:"number"`
	Free    bool `json:"free"`
	Minutes int  `json:"minutes"` // until it is done
}

// Card pays for the washing.
type Card struct {
	Number int `json:"number"`
	Cents  int `json:"cents"` // what is left on it
}

// APIError is an error that the company sent.
type APIError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Status    int    `json:"-"` // of the HTTP response
	RequestID string `json:"-"` // to ask the company about it
}

// Error returns the code, the message and the request id.
func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s (request %s)", e.Code, e.Message, e.RequestID)
}

// response is the wrapper around every answer. Data and Error are pointers, so that
// nil means missing or null, and everything else was sent.
type response[T any] struct {
	Data  *T        `json:"data"`
	Error *APIError `json:"error"`
	Meta  struct {
		RequestID string `json:"request_id"`
	} `json:"meta"`
}

// Get asks for path and returns the data in the answer.
func Get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var none T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return none, fmt.Errorf("get %s: %w", path, err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return none, fmt.Errorf("get %s: %w", path, err)
	}
	defer resp.Body.Close()

	var answer response[T]
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return none, fmt.Errorf("get %s: status %s: %w", path, resp.Status, err)
	}
	if answer.Error != nil {
		answer.Error.Status = resp.StatusCode
		answer.Error.RequestID = answer.Meta.RequestID
		return none, answer.Error
	}
	if resp.StatusCode != http.StatusOK {
		return none, fmt.Errorf("get %s: status %s, request %s", path, resp.Status, answer.Meta.RequestID)
	}
	if answer.Data == nil {
		return none, fmt.Errorf("get %s: no data in the answer, request %s", path, answer.Meta.RequestID)
	}
	return *answer.Data, nil
}

// Machines returns the washing machines of the house.
func (c *Client) Machines(ctx context.Context) ([]Machine, error) {
	return Get[[]Machine](ctx, c, "/machines")
}

// Card returns the card with this number.
func (c *Client) Card(ctx context.Context, number int) (Card, error) {
	return Get[Card](ctx, c, fmt.Sprintf("/cards/%d", number))
}
