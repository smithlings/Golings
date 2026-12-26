// Sound: keeps the data as raw JSON and decodes it into T in a second step.

package laundry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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

// response is the wrapper around every answer.
type response struct {
	Data  json.RawMessage `json:"data"`
	Error *APIError       `json:"error"`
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return none, fmt.Errorf("get %s: status %s: %w", path, resp.Status, err)
	}
	var answer response
	if err := json.Unmarshal(body, &answer); err != nil {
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
	if len(answer.Data) == 0 || string(answer.Data) == "null" {
		return none, fmt.Errorf("get %s: no data in the answer, request %s", path, answer.Meta.RequestID)
	}
	var data T
	if err := json.Unmarshal(answer.Data, &data); err != nil {
		return none, fmt.Errorf("get %s: request %s: %w", path, answer.Meta.RequestID, err)
	}
	return data, nil
}

// Machines returns the washing machines of the house.
func (c *Client) Machines(ctx context.Context) ([]Machine, error) {
	return Get[[]Machine](ctx, c, "/machines")
}

// Card returns the card with this number.
func (c *Client) Card(ctx context.Context, number int) (Card, error) {
	return Get[Card](ctx, c, fmt.Sprintf("/cards/%d", number))
}
