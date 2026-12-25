// Wrong: keeps a label only after it was bought, and repeats that come before that buy another one.

package labels

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Parcel is what a shop wants a label for.
type Parcel struct {
	To    string `json:"to"`
	Grams int    `json:"grams"`
}

// Buy buys a label from the post and returns its number. This can take some seconds. When
// ctx ends, Buy stops waiting and returns an error that wraps ctx.Err(). The post may have
// sold the label all the same.
type Buy func(ctx context.Context, shop string, p Parcel) (number string, err error)

// saleLimit is how long the post may take. After that nobody knows whether it has sold the
// label, so the key stays taken, and somebody has to ask the post.
const saleLimit = 30 * time.Second

// unclear is the answer when the time was up. The status is 504, because a 409 or a 502 would
// make the program of the shop try again, and that cannot help here.
const unclear = "the post did not answer in time, and nobody knows whether it sold this label. " +
	"Somebody has to look at this order. Do not send it again with a new key"

// orderID tells the orders apart. A key alone does not, because each shop makes up its own.
type orderID struct{ shop, key string }

type label struct {
	parcel Parcel
	number string // empty if nobody knows whether the post sold it
}

type desk struct {
	buy Buy

	mu     sync.Mutex
	bought map[orderID]label
}

// Routes returns the handler for the whole API.
func Routes(buy Buy) http.Handler {
	d := &desk{buy: buy, bought: map[orderID]label{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /labels", d.order)
	return mux
}

func (d *desk) order(w http.ResponseWriter, r *http.Request) {
	// Another server stands in front of this one. It checks who is asking and sets Shop.
	shop, key := r.Header.Get("Shop"), r.Header.Get("Idempotency-Key")
	if shop == "" || key == "" {
		http.Error(w, "the headers Shop and Idempotency-Key are required", http.StatusBadRequest)
		return
	}
	var p Parcel
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10_000)).Decode(&p)
	if err != nil || p.To == "" || p.Grams <= 0 {
		http.Error(w, "a parcel needs to and grams", http.StatusBadRequest)
		return
	}

	id := orderID{shop, key}
	d.mu.Lock()
	known, ok := d.bought[id]
	d.mu.Unlock()
	if ok {
		if known.parcel != p {
			http.Error(w, "this key belongs to another parcel", http.StatusUnprocessableEntity)
			return
		}
		if known.number == "" {
			http.Error(w, unclear, http.StatusGatewayTimeout)
			return
		}
		writeLabel(w, known.number)
		return
	}

	// The context of the request ends when the shop hangs up. This one does not.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), saleLimit)
	defer cancel()
	number, err := d.buy(ctx, shop, p)
	if err != nil && ctx.Err() == nil {
		http.Error(w, "the post did not sell the label", http.StatusBadGateway)
		return
	}
	d.mu.Lock()
	d.bought[id] = label{p, number}
	d.mu.Unlock()
	if err != nil {
		http.Error(w, unclear, http.StatusGatewayTimeout)
		return
	}
	writeLabel(w, number)
}

func writeLabel(w http.ResponseWriter, number string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"number": number}) // it fails only when the shop has gone
}
