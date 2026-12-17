// I AM NOT DONE

// Anything beyond a plain GET needs a *http.Request you build yourself, and
// most APIs then want headers: what you are sending (Content-Type) and who
// you are (Authorization). Set them on req.Header before client.Do.
//
//	req.Header.Set("Accept", "application/json")
//	req.Header.Set("Authorization", "Bearer "+token)
//
// Header.Set canonicalises the name, so "content-type" and "Content-Type"
// are the same header.
//
// TODO:
//  1. Tell the server the body is JSON (Content-Type: application/json).
//  2. Authenticate with the token as a bearer token.
//
// Ask yourself: Which header tells the server how to read the body you send?
package issues

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Issue is a new bug report.
type Issue struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Create files issue with the tracker at url and returns its number.
func Create(ctx context.Context, client *http.Client, url, token string, issue Issue) (int, error) {
	payload, err := json.Marshal(issue)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	// set the headers here

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return 0, fmt.Errorf("create issue: %s", resp.Status)
	}
	var created struct {
		Number int `json:"number"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return 0, fmt.Errorf("create issue: %w", err)
	}
	return created.Number, nil
}
