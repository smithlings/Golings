// I AM NOT DONE

// This exercise is a small API client, built the way most Go SDKs are. It
// needs structs and methods, JSON tags, a sentinel error wrapped with %w,
// and everything from this chapter.
//
// A caller should be able to tell "that repo does not exist" apart from
// "the API is broken", so a 404 is reported as the sentinel ErrNotFound,
// which callers test with errors.Is.
//
// url.JoinPath joins a base URL and path segments without doubled or
// missing slashes.
//
// Ask yourself: Which error should a caller check for, and why must it wrap the
// sentinel?
//
// Done when: Client.Get sends GET <BaseURL>/repos/<owner>/<name> with ctx
// and the header Accept: application/vnd.github+json, returns the decoded
// Repo on 200, an error wrapping ErrNotFound on 404, an error naming the
// status for anything else, and closes the response body every time.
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
