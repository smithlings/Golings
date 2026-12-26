// Wrong: ctx is checked before the request but not attached to it.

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
	if err := ctx.Err(); err != nil {
		return Repo{}, err
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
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
