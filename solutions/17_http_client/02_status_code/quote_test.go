package quote

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestQuote(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/today", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Clear is better than clever."))
	})
	mux.HandleFunc("/down", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream is down", http.StatusServiceUnavailable)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	got, err := Quote(srv.Client(), srv.URL+"/today")
	if err != nil || got != "Clear is better than clever." {
		t.Errorf("Quote(/today) = %q, %v", got, err)
	}

	got, err = Quote(srv.Client(), srv.URL+"/down")
	if err == nil {
		t.Fatalf("Quote(/down) = %q, nil. A 503 is still a valid HTTP response, so client.Get gives err == nil and the body is the error page. It must be an error, not a quote", got)
	}
	if !strings.Contains(err.Error(), "503") {
		t.Errorf("error %q should mention the status, 503", err)
	}
}

func TestQuoteOnlyOn200(t *testing.T) {
	for _, status := range []int{201, 204, 301, 404, 500} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status) // no Location with the 301, so the client cannot follow it
			if status != http.StatusNoContent {
				fmt.Fprint(w, "not a quote")
			}
		}))
		got, err := Quote(srv.Client(), srv.URL)
		srv.Close()
		if err == nil || got != "" {
			t.Errorf("Quote with answer %d = %q, %v; want no quote and an error", status, got, err)
		} else if !strings.Contains(err.Error(), strconv.Itoa(status)) {
			t.Errorf("error %q should mention the status, %d", err, status)
		}
	}
}
