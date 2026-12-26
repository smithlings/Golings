package c05

import (
	"fmt"
	"net/http"
)

type Chat struct {
	subscribe func() (<-chan string, func())
}

func (c *Chat) Live(w http.ResponseWriter, r *http.Request) {
	messages, stop := c.subscribe()
	defer stop()
	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	for out.Flush() == nil {
		select {
		case m := <-messages: // JSON, so it has no line breaks
			fmt.Fprintf(w, "data: %s\n\n", m)
		case <-r.Context().Done():
			return
		}
	}
}
