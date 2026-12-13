// This exercise is a small API client, built the way most Go SDKs are. It
// needs structs and methods, JSON tags, a sentinel error wrapped with %w,
// and everything from this chapter.
//
// A caller should be able to tell "that repo does not exist" apart from
// "the API is broken", so a 404 wraps the sentinel ErrNotFound:
//
//	return Repo{}, fmt.Errorf("repo %s/%s: %w", owner, name, ErrNotFound)
//	...
//	if errors.Is(err, repos.ErrNotFound) { ... }
//
// url.JoinPath(base, "repos", owner, name) builds the URL without doubled
// or missing slashes.
//
// TODO: implement Client.Get. It should:
//  1. send GET <BaseURL>/repos/<owner>/<name> with ctx and the header
//     Accept: application/vnd.github+json
//  2. decode the JSON into a Repo on 200
//  3. return an error wrapping ErrNotFound on 404
//  4. return an error naming the status for any other status
//  5. close the response body every time
package repos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// ErrNotFound means the repository does not exist.
var ErrNotFound = errors.New("not found")

// Repo is the part of a repository's metadata this client reads.
type Repo struct {
	FullName string `json:"full_name"`
	Stars    int    `json:"stargazers_count"`
	Archived bool   `json:"archived"`
}

// Client talks to a GitHub-style REST API.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Get fetches the repository owner/name.
func (c *Client) Get(ctx context.Context, owner, name string) (Repo, error) {
	endpoint, err := url.JoinPath(c.BaseURL, "repos", owner, name)
	if err != nil {
		return Repo{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Repo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Repo{}, fmt.Errorf("repo %s/%s: %w", owner, name, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Repo{}, fmt.Errorf("repo %s/%s: %w", owner, name, ErrNotFound)
	default:
		return Repo{}, fmt.Errorf("repo %s/%s: unexpected status %s", owner, name, resp.Status)
	}
	var repo Repo
	if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
		return Repo{}, fmt.Errorf("repo %s/%s: %w", owner, name, err)
	}
	return repo, nil
}
