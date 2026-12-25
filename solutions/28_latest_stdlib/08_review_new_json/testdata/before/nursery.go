// Package nursery sells plants to garden centres. It writes the price list that their
// programs fetch, and reads the orders that those programs send. About forty firms
// have written one, and nobody here can see their code.
package nursery

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// Plant is one entry of the price list. A plant that is sold out is not in the list.
type Plant struct {
	Name  string   `json:"name"`
	Latin string   `json:"latin,omitempty"`
	Cents int      `json:"cents"`
	Pots  []string `json:"pots"`           // the programs read null and [] alike
	Left  int      `json:"left,omitempty"` // for rare plants only, 0 if we do not count
}

// List returns the price list. A program lets nobody order more than what is left.
func List(plants []Plant) ([]byte, error) {
	out := make([]Plant, len(plants))
	for i, p := range plants {
		if p.Pots == nil {
			p.Pots = []string{}
		}
		out[i] = p
	}
	return json.Marshal(out)
}

// Version changes when a price does. The programs ask for it every minute, and
// fetch the whole list again, with all photos, if it is not the one they know.
func Version(cents map[string]int) (string, error) {
	data, err := json.Marshal(cents)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8]), nil
}

// Order is what a garden centre wants. Some of the programs leave out the count when it
// is 1, and two of them write "Count".
type Order struct {
	Plant string `json:"plant"`
	Count int    `json:"count"`
}

// ReadOrder reads an order. All programs send valid JSON in UTF-8.
func ReadOrder(data []byte) (Order, error) {
	var o Order
	if err := json.Unmarshal(data, &o); err != nil {
		return Order{}, fmt.Errorf("read order: %w", err)
	}
	if o.Plant == "" {
		return Order{}, errors.New("read order: no plant")
	}
	if o.Count == 0 {
		o.Count = 1
	}
	return o, nil
}
