// Wrong: has a wrapper for machines and one for cards, and Get knows no other data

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

type meta struct {
	RequestID string `json:"request_id"`
}

type machinesResponse struct {
	Data  *[]Machine `json:"data"`
	Error *APIError  `json:"error"`
	Meta  meta       `json:"meta"`
}

type cardResponse struct {
	Data  *Card     `json:"data"`
	Error *APIError `json:"error"`
	Meta  meta      `json:"meta"`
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

	fail := func(e *APIError, m meta, missing bool) error {
		switch {
		case e != nil:
			e.Status, e.RequestID = resp.StatusCode, m.RequestID
			return e
		case resp.StatusCode != http.StatusOK:
			return fmt.Errorf("get %s: status %s", path, resp.Status)
		case missing:
			return fmt.Errorf("get %s: no data in the answer, request %s", path, m.RequestID)
		}
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	switch data := any(&none).(type) {
	case *[]Machine:
		var answer machinesResponse
		if err := dec.Decode(&answer); err != nil {
			return none, fmt.Errorf("get %s: status %s: %w", path, resp.Status, err)
		}
		if err := fail(answer.Error, answer.Meta, answer.Data == nil); err != nil {
			return none, err
		}
		*data = *answer.Data
	case *Card:
		var answer cardResponse
		if err := dec.Decode(&answer); err != nil {
			return none, fmt.Errorf("get %s: status %s: %w", path, resp.Status, err)
		}
		if err := fail(answer.Error, answer.Meta, answer.Data == nil); err != nil {
			return none, err
		}
		*data = *answer.Data
	default:
		return none, fmt.Errorf("get %s: no wrapper for %T", path, none)
	}
	return none, nil
}

// Machines returns the washing machines of the house.
func (c *Client) Machines(ctx context.Context) ([]Machine, error) {
	return Get[[]Machine](ctx, c, "/machines")
}

// Card returns the card with this number.
func (c *Client) Card(ctx context.Context, number int) (Card, error) {
	return Get[Card](ctx, c, fmt.Sprintf("/cards/%d", number))
}
