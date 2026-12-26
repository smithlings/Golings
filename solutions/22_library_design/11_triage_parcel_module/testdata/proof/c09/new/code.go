package parcel

import (
	"errors"
	"fmt"
)

func (c *Client) Find(label string) (Parcel, error) {
	p, ok := c.parcels[label]
	if !ok {
		return Parcel{}, fmt.Errorf("find %q: %w", label, ErrNotFound)
	}
	return p, nil
}

var ErrNotFound = errors.New("parcel not found")

type Parcel struct{ To string }

type Client struct {
	parcels map[string]Parcel
}
