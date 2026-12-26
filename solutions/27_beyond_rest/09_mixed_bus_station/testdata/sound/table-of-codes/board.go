// Sound: the codes and their statuses are in a map.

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
			notice, err = stream.Recv()
		}
	})
}

var httpStatus = map[codes.Code]int{
	codes.NotFound:         http.StatusNotFound,
	codes.Unavailable:      http.StatusServiceUnavailable,
	codes.DeadlineExceeded: http.StatusServiceUnavailable,
}

// fail answers with the status that fits an error of the station.
func fail(w http.ResponseWriter, err error) {
	code, ok := httpStatus[status.Code(err)]
	if !ok {
		code = http.StatusBadGateway
	}
	http.Error(w, http.StatusText(code), code)
}
