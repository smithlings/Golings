// Sound: Concert has methods of its own, which win over those of Day

package concerts

import (
	"encoding/json"
	"io"
)

// Concert is one evening of the tour.
type Concert struct {
	Day     `json:"day"`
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

// MarshalJSON writes a concert for the website.
func (c Concert) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Day     Day    `json:"day"`
		City    string `json:"city"`
		SoldOut bool   `json:"sold_out"`
	}{c.Day, c.City, c.SoldOut})
}

// UnmarshalJSON reads what MarshalJSON writes.
func (c *Concert) UnmarshalJSON(data []byte) error {
	var fields struct {
		Day     Day    `json:"day"`
		City    string `json:"city"`
		SoldOut bool   `json:"sold_out"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*c = Concert{fields.Day, fields.City, fields.SoldOut}
	return nil
}
