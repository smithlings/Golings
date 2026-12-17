package issues

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func tracker() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer s3cret" {
			http.Error(w, "missing or wrong bearer token", http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "send JSON", http.StatusUnsupportedMediaType)
			return
		}
		var issue Issue
		if err := json.NewDecoder(r.Body).Decode(&issue); err != nil || issue.Title == "" {
			http.Error(w, "bad issue", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"number": 42}`))
	}))
}

func TestCreate(t *testing.T) {
	srv := tracker()
	defer srv.Close()

	n, err := Create(t.Context(), srv.Client(), srv.URL, "s3cret", Issue{Title: "panic on empty config", Body: "steps..."})
	if err != nil {
		t.Fatalf("Create: %v (the tracker answers 401 without a valid bearer token, 415 when the body is not declared as JSON)", err)
	}
	if n != 42 {
		t.Errorf("Create returned issue %d, want 42", n)
	}
}
