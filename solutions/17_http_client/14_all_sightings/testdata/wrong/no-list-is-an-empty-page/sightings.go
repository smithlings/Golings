// Wrong: an answer without a list counts as an empty last page.

package sightings

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
)

// Sighting is one entry in the club's list.
type Sighting struct {
	ID      int    `json:"id"`
	Species string `json:"species"`
	Count   int    `json:"count"`
}

type answer struct {
	Sightings []Sighting `json:"sightings"`
	Next      *string    `json:"next"`
}

// Sightings yields everything that was seen in region, page after page. base is the
// address of the server, such as https://birds.example.
func Sightings(ctx context.Context, client *http.Client, base, region string) iter.Seq2[Sighting, error] {
	return func(yield func(Sighting, error) bool) {
		query := url.Values{"region": {region}}
		seen := map[string]bool{}
		for {
			p, err := fetch(ctx, client, base+"/sightings?"+query.Encode())
			if err != nil {
				yield(Sighting{}, fmt.Errorf("sightings in %s: %w", region, err))
				return
			}
			for _, s := range p.Sightings {
				if !yield(s, nil) {
					return
				}
			}
			if p.Next == nil {
				return
			}
			if seen[*p.Next] {
				yield(Sighting{}, fmt.Errorf("sightings in %s: the server sent the cursor %q twice", region, *p.Next))
				return
			}
			seen[*p.Next] = true
			query.Set("cursor", *p.Next)
		}
	}
}

// fetch gets one page. The body is closed when it returns.
func fetch(ctx context.Context, client *http.Client, address string) (answer, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return answer{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return answer{}, fmt.Errorf("status %s", resp.Status)
	}
	var p answer
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return answer{}, fmt.Errorf("read a page: %w", err)
	}
	return p, nil
}
