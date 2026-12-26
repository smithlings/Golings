// This exercise is a small API client. It needs structs and methods, JSON
// tags, a sentinel error wrapped with %w, and everything from this chapter.
//
// A caller should be able to tell "that repo does not exist" apart from
// "the API is broken", so a 404 is reported as the sentinel ErrNotFound,
// which callers test with errors.Is.
//
// Ask yourself: Which error should a caller check for, and why must it wrap the
// sentinel?
//
// Done when:
//
//   - Client.Get sends GET <BaseURL>/repos/<owner>/<name> with ctx and the
//     header Accept: application/vnd.github+json. BaseURL may end in a slash.
//   - Owner and name are one path segment each, whatever they contain. A name
//     such as "go/issues" must not reach another endpoint. Look in net/url.
//   - On 200 it returns the decoded Repo.
//   - On 404 the error wraps ErrNotFound. For any other status the error names
//     the status.
//   - When ctx ends, the error wraps ctx.Err().
//   - The response body is closed every time.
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
	endpoint, err := url.JoinPath(c.BaseURL, "repos", url.PathEscape(owner), url.PathEscape(name))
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
