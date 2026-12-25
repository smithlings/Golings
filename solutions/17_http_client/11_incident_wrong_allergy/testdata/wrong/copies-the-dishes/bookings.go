// Wrong: a field that was left out still keeps the value of the guest before.

package kitchen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
)

// Guest is one booking for the evening.
type Guest struct {
	Name    string   `json:"name"`
	Table   int      `json:"table"`
	Allergy string   `json:"allergy"` // empty if there is none
	Dishes  []string `json:"dishes"`
}

// FetchGuests asks the booking service for the guests of an evening. The answer
// is a JSON array. It is read guest by guest, because a wedding can be long.
func FetchGuests(ctx context.Context, client *http.Client, url string) ([]Guest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("fetch guests: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch guests: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch guests: %s", resp.Status)
	}

	dec := json.NewDecoder(resp.Body)
	if _, err := dec.Token(); err != nil { // the opening bracket
		return nil, fmt.Errorf("fetch guests: %w", err)
	}
	var guests []Guest
	var g Guest
	for dec.More() {
		if err := dec.Decode(&g); err != nil {
			return nil, fmt.Errorf("fetch guests: guest %d: %w", len(guests)+1, err)
		}
		guest := g
		guest.Dishes = slices.Clone(g.Dishes)
		guests = append(guests, guest)
	}
	if _, err := dec.Token(); err != nil { // the closing bracket
		return nil, fmt.Errorf("fetch guests: %w", err)
	}
	return guests, nil
}
