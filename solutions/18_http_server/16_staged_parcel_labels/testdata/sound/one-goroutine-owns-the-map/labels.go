// Sound: one goroutine owns the map, and everything that needs the map is sent to it. No lock.

package labels

import (
	"context"
	"encoding/json"
	"net/http"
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

// label is there from the moment its order comes, and gets its number later.
type label struct {
	parcel Parcel
	done   chan struct{} // closed when the post has answered
	status int           // of the answer. Read it and number after done.
	number string
}

type desk struct {
	buy  Buy
	todo chan func(map[orderID]*label) // what the owner of the map does next
}

// Routes returns the handler for the whole API.
func Routes(buy Buy) http.Handler {
	d := &desk{buy: buy, todo: make(chan func(map[orderID]*label))}
	go func() {
		labels := map[orderID]*label{}
		for f := range d.todo {
			f(labels)
		}
	}()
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
	var l *label
	var ok bool
	got := make(chan struct{})
	d.todo <- func(m map[orderID]*label) {
		if l, ok = m[id]; !ok {
			l = &label{parcel: p, done: make(chan struct{})}
			m[id] = l
		}
		close(got)
	}
	<-got

	switch {
	case !ok:
		d.fill(r.Context(), id, l)
	case l.parcel != p:
		http.Error(w, "this key belongs to another parcel", http.StatusUnprocessableEntity)
		return
	default:
		select {
		case <-l.done:
		case <-r.Context().Done():
			return // the shop has gone, and nobody reads an answer
		}
	}
	switch l.status {
	case http.StatusCreated:
		writeLabel(w, l.number)
	case http.StatusBadGateway:
		http.Error(w, "the post did not sell the label", l.status)
	default:
		http.Error(w, unclear, l.status)
	}
}

// fill buys the label. It frees the key only if the post said in time that it sold nothing.
func (d *desk) fill(ctx context.Context, id orderID, l *label) {
	defer close(l.done)
	l.status = http.StatusGatewayTimeout // until more is known, also if buy panics

	// The context of the request ends when the shop hangs up. This one does not.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saleLimit)
	defer cancel()
	number, err := d.buy(ctx, id.shop, l.parcel)
	switch {
	case err == nil:
		l.status, l.number = http.StatusCreated, number
	case ctx.Err() == nil:
		l.status = http.StatusBadGateway
		d.todo <- func(m map[orderID]*label) { delete(m, id) }
	}
}

func writeLabel(w http.ResponseWriter, number string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"number": number}) // it fails only when the shop has gone
}
