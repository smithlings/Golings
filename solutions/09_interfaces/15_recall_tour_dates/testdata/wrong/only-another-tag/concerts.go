// Wrong: the tag was never the problem

package concerts

import (
	"encoding/json"
	"io"
)

// Concert is one evening of the tour.
type Concert struct {
	Day     `json:"day,omitzero"`
	City    string `json:"city"`
	SoldOut bool   `json:"sold_out"`
}

// Next returns the first concert from today on that still has tickets.
func Next(tour []Concert, today Day) (Concert, bool) {
	for _, c := range tour {
		if !c.Before(today) && !c.SoldOut {
			return c, true
		}
	}
	return Concert{}, false
}

// Write sends the tour to the website.
func Write(w io.Writer, tour []Concert) error {
	if tour == nil {
		tour = []Concert{} // written as [], where nil would be null
	}
	return json.NewEncoder(w).Encode(tour)
}

// Read reads a tour that Write has written.
func Read(r io.Reader) ([]Concert, error) {
	var tour []Concert
	if err := json.NewDecoder(r).Decode(&tour); err != nil {
		return nil, err
	}
	return tour, nil
}
