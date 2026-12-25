// Small shops buy the labels for their parcels from this server, and the server buys them
// from the post. Each label costs money. Sometimes a shop sends its order and gets no
// answer, because the Wi-Fi went away. It cannot know whether the label was bought, so its
// program sends the order again. Last month 212 labels were paid twice.
//
// The server cannot tell a repeat from a second parcel that looks the same, unless the
// shop says so. For that the shop makes up a random text for each order, an idempotency
// key, and sends it in a header each time it sends that order. You saw this from the side
// of the client in 17_http_client/09. The server does the work once for each key, and
// every repeat gets the first answer.
//
// This exercise comes in two stages. Stage 2 adds tests, and the runner shows it once
// stage 1 passes. The map or struct that you keep in memory stands in for a table in a
// database.
//
// Ask yourself: What do you have to know about the first order when a second one comes
// with the same key?
//
// Done when: the handler from Routes buys one label for each order, however often the
// order comes.
//
//   - A repeat has the shop, the key and the Parcel of an order whose label was bought. It
//     gets the same status and body as that order. JSON with other spaces is still the
//     same Parcel.
//   - Another key is another order, also for the same Parcel.
//   - Two shops can use the same key, and each gets its own label.
//   - If a key comes back from the same shop with another Parcel, the answer is 422. No
//     label is bought, and the first order keeps its answer.
//   - Many shops can order at the same time.
//   - Stage 2 follows. The runner shows it when you get there.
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

// label is there from the moment its order comes, and gets its number later.
type label struct {
	parcel Parcel
	done   chan struct{} // closed when the post has answered
	status int           // of the answer. Read it and number after done.
	number string
}

type desk struct {
	buy Buy

	mu     sync.Mutex
	labels map[orderID]*label
}

// Routes returns the handler for the whole API.
func Routes(buy Buy) http.Handler {
	d := &desk{buy: buy, labels: map[orderID]*label{}}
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
	l, ok := d.labels[id]
	if !ok {
		l = &label{parcel: p, done: make(chan struct{})}
		d.labels[id] = l
	}
	d.mu.Unlock()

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
		d.mu.Lock()
		delete(d.labels, id)
		d.mu.Unlock()
	}
}

func writeLabel(w http.ResponseWriter, number string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"number": number}) // it fails only when the shop has gone
}
