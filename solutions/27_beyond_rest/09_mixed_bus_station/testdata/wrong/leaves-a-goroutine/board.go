// Wrong: the handler returns, and the goroutine that receives stays.

package busstation

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Board returns a handler that passes on the notices of one line.
func Board(client StationClient) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last, err := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
		if err != nil {
			last = 0 // a new visitor
		}
		stream, err := client.Watch(r.Context(), &WatchRequest{Line: r.PathValue("line"), After: last})
		if err != nil {
			fail(w, err)
			return
		}
		// Only the first message tells whether the call worked, and only before the first
		// byte of the answer can we still choose a status.
		notice, err := stream.Recv()
		if err != nil {
			fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		type message struct {
			notice *Notice
			err    error
		}
		next := make(chan message)
		go func() {
			for {
				n, err := stream.Recv()
				next <- message{n, err}
				if err != nil {
					return
				}
			}
		}()
		for err == nil {
			if notice.GetId() > last { // the station repeats the newest one
				last = notice.GetId()
				data, err := json.Marshal(map[string]string{"text": notice.GetText()})
				if err != nil {
					return
				}
				fmt.Fprintf(w, "id: %d\ndata: %s\n\n", last, data)
			}
			if err := http.NewResponseController(w).Flush(); err != nil {
				return
			}
			select {
			case n := <-next:
				notice, err = n.notice, n.err
			case <-r.Context().Done():
				return
			}
		}
	})
}

// fail answers with the status that fits an error of the station.
func fail(w http.ResponseWriter, err error) {
	switch status.Code(err) {
	case codes.NotFound:
		http.Error(w, "there is no such line", http.StatusNotFound)
	case codes.Unavailable, codes.DeadlineExceeded:
		http.Error(w, "the station does not answer, try again later", http.StatusServiceUnavailable)
	default:
		http.Error(w, "the station has a problem", http.StatusBadGateway)
	}
}
