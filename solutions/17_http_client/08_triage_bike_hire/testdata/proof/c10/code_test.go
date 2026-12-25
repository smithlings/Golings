package c10

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTypedTextChangesTheRequest(t *testing.T) {
	var near string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		near = r.URL.Query().Get("near")
		io.WriteString(w, "[]")
	}))
	defer srv.Close()
	c := &Client{base: srv.URL}
	if _, err := c.FindStations(t.Context(), "Harbour"); err != nil || near != "Harbour" {
		t.Fatalf("near = %q, %v", near, err)
	}
	if _, err := c.FindStations(t.Context(), "Lock&Quay"); err != nil || near != "Lock" {
		t.Errorf("near = %q, %v, want it cut at the &", near, err)
	}
	if _, err := c.FindStations(t.Context(), "Mill Lane"); err == nil {
		t.Error("a name with a space was accepted")
	}
}
