package parcel

import (
	"maps"
	"slices"
)

func (c *Client) Carriers() []string {
	return slices.Collect(maps.Keys(c.prices))
}

type Client struct {
	prices map[string]int
}

func NewClient(prices map[string]int) *Client { return &Client{prices} }
