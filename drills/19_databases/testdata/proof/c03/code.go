package c03

import "context"

func (s *Store) Calendar(ctx context.Context) ([]Page, error) {
	var pages []Page
	for _, season := range []string{"spring", "summer", "autumn", "winter"} {
		seeds, err := s.SeedsFor(ctx, season)
		if err != nil {
			return nil, err
		}
		pages = append(pages, Page{Season: season, Seeds: seeds})
	}
	return pages, nil
}

type Page struct {
	Season string
	Seeds  []string
}

type Store struct {
	SeedsFor func(ctx context.Context, season string) ([]string, error)
}
