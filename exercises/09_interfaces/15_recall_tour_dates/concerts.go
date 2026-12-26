// I AM NOT DONE

// A band plays in many cities, and its website shows the tour. The website gets the concerts from this
// package as JSON. Until last week Concert had a text for the day. Now it has a Day, which can be
// compared, and Next is much shorter than before.
//
// Since then the website shows a list of days and nothing else: no city, and no word about
// sold-out concerts. Nobody has seen an error.
//
// Done when:
//
//   - Write writes the concerts as a JSON array, in the order of the list. A concert looks like this:
//     {"day":"2026-05-01","city":"Hull","sold_out":true}
//   - Read reads such an array, also one with spaces and line breaks in it, and returns the same
//     concerts.
//   - Read returns an error for a day that does not exist, such as "2026-02-30".
//   - Next returns the first concert in the list that is on the given day or later, and is not sold
//     out. It returns false when there is none.
//   - A Day alone is still written as "2026-05-01", and ParseDay reads one as it does today.
//
// A Concert has the Day in Day, the name of the city in City, and SoldOut.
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
