// A web page can listen to a server without a library and without a new protocol. The
// server answers one GET request and never finishes the answer. That is called
// server-sent events, SSE for short. In the page it is one line:
// new EventSource("/live"). On the wire it is text:
//
//	id: 7
//	data: {"text":"hello"}
//
// Each event ends with an empty line, so data must not contain a line break. JSON never
// does. When the connection breaks, the browser connects again by itself and sends
// the id of the last event it got, in the header Last-Event-ID.
//
// net/http collects what a handler writes and sends it when there is enough or when the
// handler returns. http.NewResponseController(w).Flush() sends it now.
//
// Ask yourself: Two bids come while a phone is in a tunnel. Who knows that it missed them?
//
// Done when: Live(auction) sends the bids of an Auction (from
// NewAuction) as server-sent events.
//
//   - Each Bid is one event, with its ID as id and its JSON as data. It leaves the
//     server as soon as Place was called.
//   - The answer starts at once, with a Content-Type of text/event-stream, also when
//     there is no bid yet.
//   - A browser that comes back gets every bid after the last one it has, each once and
//     in order. One without a Last-Event-ID, or with one that is no whole number, gets all.
//   - The handler returns when the browser leaves, also when nobody bids any more, and
//     leaves no goroutine behind.
package livebids

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

// Bid is one offer. The first one has the ID 1, the next one 2, and so on.
type Bid struct {
	ID     int    `json:"id"`
	Bidder string `json:"bidder"`
	Euros  int    `json:"euros"`
}

// Auction keeps all bids. It is finished: leave it as it is.
type Auction struct {
	mu   sync.Mutex
	bids []Bid
	more chan struct{} // closed when the next bid comes
}

// NewAuction returns an Auction without bids.
func NewAuction() *Auction {
	return &Auction{more: make(chan struct{})}
}

// Place adds a bid and wakes up everybody who waits for one.
func (a *Auction) Place(bidder string, euros int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.bids = append(a.bids, Bid{len(a.bids) + 1, bidder, euros})
	close(a.more)
	a.more = make(chan struct{})
}

// After returns the bids with an ID above id, and a channel that is closed as soon as
// there is another one.
func (a *Auction) After(id int) (bids []Bid, more <-chan struct{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id = min(max(id, 0), len(a.bids))
	return a.bids[id:len(a.bids):len(a.bids)], a.more
}

// Live returns a handler that sends the bids to a browser.
func Live(auction *Auction) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		last, err := strconv.Atoi(r.Header.Get("Last-Event-ID"))
		if err != nil {
			last = 0 // a new visitor
		}
		for {
			bids, more := auction.After(last)
			for _, bid := range bids {
				data, err := json.Marshal(bid)
				if err != nil {
					return
				}
				fmt.Fprintf(w, "id: %d\ndata: %s\n\n", bid.ID, data)
				last = bid.ID
			}
			if err := http.NewResponseController(w).Flush(); err != nil {
				return
			}
			select {
			case <-more:
			case <-r.Context().Done():
				return
			}
		}
	})
}
