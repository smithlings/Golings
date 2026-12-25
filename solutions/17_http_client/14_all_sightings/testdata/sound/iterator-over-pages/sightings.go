// Sound: one iterator yields whole pages and a second one their sightings. It finds a circle before it hands out the page, and takes "" and null for the end alike.

package sightings

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"slices"
)

// Sighting is one entry in the club's list.
type Sighting struct {
	ID      int    `json:"id"`
	Species string `json:"species"`
	Count   int    `json:"count"`
}

type reader struct {
	client  *http.Client
	address string
}

// Sightings yields everything that was seen in region, page after page.
func Sightings(ctx context.Context, client *http.Client, base, region string) iter.Seq2[Sighting, error] {
	r := reader{client, base + "/sightings?region=" + url.QueryEscape(region)}
	return func(yield func(Sighting, error) bool) {
		for list, err := range r.pages(ctx) {
			if err != nil {
				yield(Sighting{}, err)
				return
			}
			for _, s := range list {
				if !yield(s, nil) {
					return
				}
			}
		}
	}
}

func (r reader) pages(ctx context.Context) iter.Seq2[[]Sighting, error] {
	return func(yield func([]Sighting, error) bool) {
		cursors := []string{""}
		for {
			list, next, err := r.page(ctx, cursors[len(cursors)-1])
			if err == nil && next != "" && slices.Contains(cursors, next) {
				err = fmt.Errorf("the cursor %q leads back", next)
			}
			if !yield(list, err) || err != nil || next == "" {
				return
			}
			cursors = append(cursors, next)
		}
	}
}

func (r reader) page(ctx context.Context, cursor string) (list []Sighting, next string, err error) {
	address := r.address
	if cursor != "" {
		address += "&cursor=" + url.QueryEscape(cursor)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	text, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("%s: %.100s", resp.Status, text)
	}
	var answer struct {
		Sightings *[]Sighting
		Next      string
	}
	if err := json.Unmarshal(text, &answer); err != nil {
		return nil, "", err
	}
	if answer.Sightings == nil {
		return nil, "", fmt.Errorf("no sightings in %.100s", text)
	}
	return *answer.Sightings, answer.Next, nil
}
