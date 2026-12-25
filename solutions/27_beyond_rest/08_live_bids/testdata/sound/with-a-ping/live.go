// Sound: a comment line every 15 seconds keeps proxies from closing a quiet connection.

package livebids

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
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
		ping := time.NewTicker(15 * time.Second)
		defer ping.Stop()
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
			case <-ping.C:
				fmt.Fprint(w, ": ping\n\n")
			case <-r.Context().Done():
				return
			}
		}
	})
}
