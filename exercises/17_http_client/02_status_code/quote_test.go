package quote

import (
	"net/http"
	"net/http/httptest"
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
