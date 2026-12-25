// I AM NOT DONE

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
	"errors"
	"net/http"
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
	return Repo{}, errors.New("not implemented")
}
