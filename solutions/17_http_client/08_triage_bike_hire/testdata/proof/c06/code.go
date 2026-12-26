package c06

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	base string
	http *http.Client
}

func (c *Client) Contract(ctx context.Context, hire string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/contracts/"+hire, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("contract %s: %s", hire, resp.Status)
	}
	return resp.Body, nil
}
