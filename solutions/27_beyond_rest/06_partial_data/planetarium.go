// A GraphQL answer is always the same wrapper. It looks like the one in
// 17_http_client/13, with one difference: data and errors can come together.
//
//	{"data": {"shows": [{"title": "Saturn", "seats": null}], "guide": null},
//	 "errors": [
//	   {"message": "till is offline", "path": ["shows", 0, "seats"]},
//	   {"message": "no answer from the staff list", "path": ["guide", "name"]}]}
//
// This is one answer with status 200, and the show is right. Each error has the path to
// what is missing: a key of the data, then the next one, or a position in a list. An
// error can sit deeper than the null, as for the guide here. When the server could not
// run the query at all, data is null or not there. Any error may come without a path.
//
// The planetarium has a screen at its door. Since the staff list is slow, it often
// stays black, although every show is running.
//
// Ask yourself: The guide is null. Which two reasons can that have?
//
// Done when: Ask returns everything an answer to the Client holds, and Tonight shows
// what it can.
//
//   - If the answer has errors, Ask returns a *QueryError with all of them, and the
//     data that came with them. The status does not matter for that.
//   - If it has none, Ask returns the data. An answer that is no JSON, or has neither
//     data nor errors, is an error with the status in its text, and no *QueryError.
//   - Tonight returns the Evening. A Show whose seats did not come has nil there.
//   - Guide is the guide's name, "nobody" when the evening has none, and "ask at the
//     desk" when the name did not come.
//   - Only when the shows did not come, Tonight returns an error. It wraps Ask's.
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
		Data   *T           `json:"data"`
		Errors []FieldError `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return none, fmt.Errorf("status %d: %w", resp.StatusCode, err)
	}
	if answer.Data == nil {
		answer.Data = &none
		if len(answer.Errors) == 0 {
			return none, fmt.Errorf("status %d: no data", resp.StatusCode)
		}
	}
	if len(answer.Errors) > 0 {
		return *answer.Data, &QueryError{answer.Errors}
	}
	return *answer.Data, nil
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
