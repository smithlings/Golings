package c02

import (
	"context"
	"encoding/json"
	"net/http"
)

type (
	App    struct{ http *http.Client }
	Work   struct{ Title, ArtistID string }
	Artist struct{ Name string }
	Row    struct{ Title, Artist string }
)

func get[T any](ctx context.Context, a *App, path string) (T, error) {
	var v T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://museum.example.com"+path, nil)
	if err != nil {
		return v, err
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return v, err
	}
	defer resp.Body.Close()
	return v, json.NewDecoder(resp.Body).Decode(&v)
}

func (a *App) FirstScreen(ctx context.Context) ([]Row, error) {
	works, err := get[[]Work](ctx, a, "/works")
	if err != nil {
		return nil, err
	}
	var rows []Row
	for _, w := range works {
		artist, err := get[Artist](ctx, a, "/artists/"+w.ArtistID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, Row{w.Title, artist.Name})
	}
	return rows, nil
}
