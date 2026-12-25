package c05

import (
	"context"
	"net/http/httptest"
	"testing"
	"testing/synctest"
)

func TestMessagesArriveAndTheHandlerEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		messages, stopped := make(chan string), false
		chat := &Chat{subscribe: func() (<-chan string, func()) { return messages, func() { stopped = true } }}
		ctx, leave := context.WithCancel(t.Context())
		w := httptest.NewRecorder()
		go chat.Live(w, httptest.NewRequest("GET", "/live", nil).WithContext(ctx))
		synctest.Wait()
		if !w.Flushed {
			t.Error("the answer has not started")
		}
		messages <- `{"text":"hello"}`
		synctest.Wait()
		if got := w.Body.String(); got != "data: {\"text\":\"hello\"}\n\n" {
			t.Errorf("the page got %q", got)
		}
		leave()
		synctest.Wait()
		if !stopped {
			t.Error("the page has left, and the handler is still running")
		}
	})
}
