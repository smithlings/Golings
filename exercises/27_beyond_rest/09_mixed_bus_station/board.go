// I AM NOT DONE

// The program of the bus station speaks gRPC. A browser cannot: it gives a page no
// access to the parts of HTTP/2 that gRPC needs. So a small web server stands in between.
// It takes the notices of a line from the station's stream and passes them on as
// server-sent events. Read the comments in station.proto before you begin. As in 03, an
// error of the station comes out of Recv, not out of Watch.
//
// It works as long as nothing goes wrong. But a line that does not exist looks like
// one without news, and travellers who come out of a tunnel miss notices or
// read the same one again.
//
// Done when: Board(client) answers GET /lines/{line}/live, where the tests put it.
//
//   - Each notice is one event, with its id, and data such as {"text":"Bus 4 is late"}.
//     It is sent at once.
//   - If the station fails before its first notice, the browser gets a status and not a
//     stream: 404 for a line that does not exist, 503 when the station is Unavailable
//     or its time was up, 502 for everything else.
//   - A browser that comes back gets the notices it missed, and none that it has. The
//     station is asked only for what came after its Last-Event-ID. If that is no whole
//     number, the browser gets all. Its answer starts at once, also when it missed
//     nothing.
//   - When the station's stream ends later, the answer ends too. The browser then
//     connects again by itself. (After a status like 503 it does not: there the page has
//     to make a new EventSource.)
//   - When the browser leaves, the station's stream ends, and no goroutine stays behind.
//     Nothing else ends the answer, also when there is no news for hours.
//   - The station's own words about an error never reach the browser.
package busstation

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Board returns a handler that passes on the notices of one line.
func Board(client StationClient) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		stream, err := client.Watch(r.Context(), &WatchRequest{Line: r.PathValue("line")})
		if err != nil {
			return
		}
		for {
			notice, err := stream.Recv()
			if err != nil {
				return
			}
			data, err := json.Marshal(map[string]string{"text": notice.GetText()})
			if err != nil {
				return
			}
			fmt.Fprintf(w, "id: %d\ndata: %s\n\n", notice.GetId(), data)
			if err := http.NewResponseController(w).Flush(); err != nil {
				return
			}
		}
	})
}
