// Package album sends the photos of an album to a server.
package album

import "fmt"

// Album is one album of a customer.
type Album struct {
	sent int
}

// Upload sends the photos to the server and returns their links. The page shows the
// photos in the order of the links. An error names the photo that was not sent.
func (a *Album) Upload(photos []string, send func(photo string) (link string, err error)) ([]string, error) {
	var links []string
	for _, photo := range photos {
		link, err := send(photo)
		if err != nil {
			return nil, fmt.Errorf("upload %s: %w", photo, err)
		}
		links = append(links, link)
		a.sent++
	}
	return links, nil
}

// Sent returns how many photos were sent.
func (a *Album) Sent() int {
	return a.sent
}
