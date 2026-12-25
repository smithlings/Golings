// Sound: the data stays raw JSON until it is known whether there is any.

package partialdata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

// Client talks to the planetarium's GraphQL server.
type Client struct {
	URL  string
	HTTP *http.Client
}

// QueryError holds the errors of one answer.
type QueryError struct {
	Errors []FieldError
}

// FieldError is one of them.
type FieldError struct {
	Message string `json:"message"`
	Path    []any  `json:"path"` // strings, and a float64 for a position in a list
}

// Error returns the first message and how many there are.
func (e *QueryError) Error() string {
	return fmt.Sprintf("%s (%d errors)", e.Errors[0].Message, len(e.Errors))
}

// Evening is what the screen shows.
type Evening struct {
	Shows []Show
	Guide string
}

// Show is one show of the evening.
type Show struct {
	Title string `json:"title"`
	Seats *int   `json:"seats"` // still free
}

// Ask sends a query and returns the data of the answer.
func Ask[T any](ctx context.Context, c *Client, query string) (T, error) {
	var none T
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return none, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return none, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return none, err
	}
	defer resp.Body.Close()

	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []FieldError    `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return none, fmt.Errorf("status %d: %w", resp.StatusCode, err)
	}
	var data T
	if len(answer.Data) > 0 && string(answer.Data) != "null" {
		if err := json.Unmarshal(answer.Data, &data); err != nil {
			return none, fmt.Errorf("status %d: %w", resp.StatusCode, err)
		}
	} else if len(answer.Errors) == 0 {
		return none, fmt.Errorf("status %d: no data", resp.StatusCode)
	}
	if len(answer.Errors) > 0 {
		return data, &QueryError{answer.Errors}
	}
	return data, nil
}

// Tonight asks what the screen has to show.
func Tonight(ctx context.Context, c *Client) (Evening, error) {
	data, err := Ask[struct {
		Shows []Show
		Guide *struct{ Name string }
	}](ctx, c, `{ shows { title seats } guide { name } }`)
	if err != nil && data.Shows == nil {
		return Evening{}, fmt.Errorf("tonight: %w", err)
	}
	evening := Evening{Shows: data.Shows, Guide: "nobody"}
	if data.Guide != nil {
		evening.Guide = data.Guide.Name
	} else if missing(err, "guide") {
		evening.Guide = "ask at the desk"
	}
	return evening, nil
}

// missing reports whether err says that something at or below field did not come.
func missing(err error, field string) bool {
	q, ok := errors.AsType[*QueryError](err)
	if !ok {
		return false
	}
	return slices.ContainsFunc(q.Errors, func(e FieldError) bool {
		return len(e.Path) > 0 && e.Path[0] == field
	})
}
