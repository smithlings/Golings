package repos

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func api(t *testing.T) *Client {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/{owner}/{name}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			http.Error(w, "set the Accept header", http.StatusNotAcceptable)
			return
		}
		switch r.PathValue("owner") + "/" + r.PathValue("name") {
		case "golang/go":
			w.Write([]byte(`{"full_name":"golang/go","stargazers_count":130000,"archived":false,"forks":18000}`))
		case "acme/broken":
			http.Error(w, "boom", http.StatusInternalServerError)
		default:
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL + "/", HTTP: srv.Client()}
}

func TestGet(t *testing.T) {
	c := api(t)
	repo, err := c.Get(t.Context(), "golang", "go")
	if err != nil {
		t.Fatalf("Get(golang/go): %v", err)
	}
	if want := (Repo{FullName: "golang/go", Stars: 130000}); repo != want {
		t.Errorf("Get(golang/go) = %+v, want %+v", repo, want)
	}
}

func TestGetNotFound(t *testing.T) {
	_, err := api(t).Get(t.Context(), "golang", "nope")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(golang/nope) = %v, want an error wrapping ErrNotFound", err)
	}
}

func TestGetServerError(t *testing.T) {
	_, err := api(t).Get(t.Context(), "acme", "broken")
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(acme/broken) = %v, want an error that is not ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error %q should name the status", err)
	}
}
