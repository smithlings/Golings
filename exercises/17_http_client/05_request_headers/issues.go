// I AM NOT DONE

// Anything beyond a plain GET needs a *http.Request you build yourself, and
// most APIs then want headers: what you are sending (Content-Type) and who
// you are (Authorization). They live on req.Header and must be in place
// before client.Do sends the request.
//
//	req.Header.Set("Accept-Language", "en")
//
// Header.Set canonicalises the name, so "content-type" and "Content-Type"
// are the same header.
//
// Ask yourself: Which header tells the server how to read the body you send?
//
// Done when: Create files the Issue with a tracker that accepts only JSON
// bodies and bearer-token auth, and returns the new issue's number.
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
