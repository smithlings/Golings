package items

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func server(t *testing.T) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/items/lamp", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("brass lamp"))
	})
	mux.HandleFunc("/items/ghost", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no such item", http.StatusNotFound)
	})
	mux.HandleFunc("/items/busy", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "slow down", http.StatusTooManyRequests)
	})
	mux.HandleFunc("/items/broken", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "oops", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, HTTP: srv.Client()}
}

func TestGet(t *testing.T) {
	c := server(t)
	tests := []struct {
		id   string
		text string
		is   error // nil means no error expected
		not  error // an error the result must not match
	}{
		{"lamp", "brass lamp", nil, nil},
		{"ghost", "", ErrNotFound, ErrRateLimited},
		{"busy", "", ErrRateLimited, ErrNotFound},
		{"broken", "", nil, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			text, err := c.Get(context.Background(), tt.id)
			wantErr := tt.is != nil || tt.id == "broken"
			if (err != nil) != wantErr {
				t.Fatalf("Get(%q) error = %v, want error: %v", tt.id, err, wantErr)
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("Get(%q) error %q does not match %v", tt.id, err, tt.is)
			}
			if tt.not != nil && errors.Is(err, tt.not) {
				t.Errorf("Get(%q) error %q matches %v, which is the wrong cause", tt.id, err, tt.not)
			}
			if text != tt.text {
				t.Errorf("Get(%q) = %q, want %q", tt.id, text, tt.text)
			}
		})
	}
}

func TestGetOrDefault(t *testing.T) {
	c := server(t)
	tests := []struct {
		id      string
		want    string
		wantErr error // nil means the call must succeed
	}{
		{"lamp", "brass lamp", nil},
		{"ghost", "no description", nil},
		{"busy", "", ErrRateLimited},
		{"broken", "", errAny},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			got, err := c.GetOrDefault(context.Background(), tt.id, "no description")
			switch {
			case tt.wantErr == nil && err != nil:
				t.Fatalf("GetOrDefault(%q) returned error %q, want the fallback or text", tt.id, err)
			case tt.wantErr == errAny && err == nil:
				t.Fatalf("GetOrDefault(%q) returned no error for a server failure", tt.id)
			case tt.wantErr != nil && tt.wantErr != errAny && !errors.Is(err, tt.wantErr):
				t.Fatalf("GetOrDefault(%q) error = %v, want %v", tt.id, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("GetOrDefault(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

var errAny = errors.New("any error")
