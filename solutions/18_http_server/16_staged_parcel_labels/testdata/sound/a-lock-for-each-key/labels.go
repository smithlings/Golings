// Sound: each key has a lock of its own. Who waited for it looks again, and buys the label if the one before did not get it.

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

type orderID struct{ shop, key string }

type label struct {
	mu      sync.Mutex
	parcel  Parcel // of the order that was bought, or may have been
	number  string
	unclear bool // whether the post sold it
}

type desk struct {
	buy    Buy
	labels sync.Map // from orderID to *label
}

// Routes returns the handler for the whole API.
func Routes(buy Buy) http.Handler {
	d := &desk{buy: buy}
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

	entry, _ := d.labels.LoadOrStore(orderID{shop, key}, &label{})
	l := entry.(*label)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.number == "" && !l.unclear {
		// The context of the request ends when the shop hangs up. This one does not.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), saleLimit)
		defer cancel()
		l.parcel, l.unclear = p, true // it stays so if buy panics
		number, err := d.buy(ctx, shop, p)
		l.number, l.unclear = number, err != nil && ctx.Err() != nil
		if err != nil && !l.unclear {
			l.number = ""
			http.Error(w, "the post did not sell the label", http.StatusBadGateway)
			return
		}
	}
	if l.parcel != p {
		http.Error(w, "this key belongs to another parcel", http.StatusUnprocessableEntity)
		return
	}
	if l.unclear {
		http.Error(w, unclear, http.StatusGatewayTimeout)
		return
	}
	writeLabel(w, l.number)
}

func writeLabel(w http.ResponseWriter, number string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"number": number}) // it fails only when the shop has gone
}
