package c07

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShutdownDoesNotWaitForTheInvoice(t *testing.T) {
	started, mailServer, sent := make(chan bool), make(chan bool), make(chan bool, 1)
	shop := &Shop{
		save: func(*http.Request) (string, error) { return "71", nil },
		sendInvoice: func(context.Context, string) error {
			started <- true
			<-mailServer // slow
			sent <- true
			return nil
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(shop.Order))
	defer srv.Close()
	resp, err := http.Post(srv.URL, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	<-started
	if err := srv.Config.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	// Here main returns, and the program ends.
	if len(sent) != 0 || resp.StatusCode != http.StatusCreated {
		t.Errorf("status %d, %d invoices sent, want 201 and none", resp.StatusCode, len(sent))
	}
	close(mailServer)
}
