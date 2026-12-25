package parcel

import (
	"cmp"
	"net/http"
	"time"
)

type Client struct {
	Key string
	// Timeout limits each call. Zero means ten seconds.
	Timeout time.Duration
}

func (c Client) http() *http.Client {
	return &http.Client{Timeout: cmp.Or(c.Timeout, 10*time.Second)}
}
