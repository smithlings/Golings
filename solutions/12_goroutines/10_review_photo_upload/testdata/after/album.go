// Package album sends the photos of an album to a server.
package album

import (
	"fmt"
	"sync"
)

// Album is one album of a customer.
type Album struct {
	mu   sync.Mutex
	sent int
}

// Upload sends the photos to the server and returns their links. The page shows the
// photos in the order of the links. An error names the photo that was not sent.
func (a *Album) Upload(photos []string, send func(photo string) (link string, err error)) ([]string, error) {
	var links []string
	var failed error
	var wg sync.WaitGroup
	for _, photo := range photos {
		wg.Go(func() {
			link, err := send(photo)

			a.mu.Lock()
			if err != nil {
				failed = fmt.Errorf("upload %s: %w", photo, err)
				return
			}
			links = append(links, link)
			a.sent++
			a.mu.Unlock()
		})
	}
	wg.Wait()

	if failed != nil {
		return nil, failed
	}
	return links, nil
}

// Sent returns how many photos were sent. The page asks once a second and
// moves the bar.
func (a *Album) Sent() int {
	return a.sent
}
