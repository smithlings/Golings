// A bird club draws a map from everything that people have seen in a region. The
// sightings come from a server that hands them out page by page. API.md is what its
// makers have written about it.
//
// A server with a long list rarely sends all of it. With each page it sends a cursor, a
// text that stands for the place where the next page begins. You cannot count ahead or
// ask for page 7. You can only follow the cursor from one page to the next.
//
// The code that draws the map should not know about any of this. It wants one loop:
//
//	for s, err := range Sightings(ctx, client, base, "Northshore") {
//		if err != nil {
//			return err // the map is not complete
//		}
//		draw(s)
//	}
//
// You wrote such an iterator in 11_generics/07. This one goes over a network, where any
// page can fail. A list that ends too early looks just like a short one, and last year
// the club printed a map with half of the birds.
//
// Ask yourself: How does the loop learn that there is nothing more, and how does it learn
// that something went wrong?
//
// Done when: Sightings yields each Sighting of the region in its order, with a nil error,
// and
//
//   - it follows API.md: the cursors, the short pages and the end of the list.
//   - every request goes through client, which can have a time limit or a password.
//   - it asks for a page only when the loop has used up the one before.
//   - if a page cannot be fetched, has another status than 200, is cut off or has no list
//     of sightings, it yields one error and ends. A bad status is in the text of the error.
//   - a cursor that the server has sent before would lead round in circles. That is an
//     error too, and no page is asked for twice.
//   - when ctx is cancelled while a page is on its way, the error wraps context.Canceled.
//   - it closes the body of a page before it yields the first sighting from it. A slow
//     loop then holds no connection.
//   - a second loop over the same iterator starts at the first page.
package sightings

import (
	"context"
	"encoding/json"
	"errors"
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
	if p.Sightings == nil {
		return answer{}, errors.New("a page has no list of sightings")
	}
	return p, nil
}
