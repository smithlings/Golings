package repos

import (
	"context"
	"errors"
	"io"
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
		case "golang/go/issues":
			w.Write([]byte(`{"full_name":"golang/go/issues","stargazers_count":1}`))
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

func TestGetEscapesNames(t *testing.T) {
	repo, err := api(t).Get(t.Context(), "golang", "go/issues")
	if err != nil || repo.FullName != "golang/go/issues" {
		t.Errorf(`Get(golang, "go/issues") = %+v, %v, want the repo the server keeps under that name: the slash belongs to the name`, repo, err)
	}
}

// transport calls before ahead of each request and records whether the body
// of every response was closed.
type transport struct {
	base   http.RoundTripper
	before func(*http.Request) error
	bodies []*body
	paths  []string
}

type body struct {
	io.ReadCloser
	closed bool
}

func (b *body) Close() error {
	b.closed = true
	return b.ReadCloser.Close()
}

func (tr *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if tr.before != nil {
		if err := tr.before(req); err != nil {
			return nil, err
		}
	}
	tr.paths = append(tr.paths, req.URL.Path)
	resp, err := tr.base.RoundTrip(req)
	if err == nil {
		b := &body{ReadCloser: resp.Body}
		tr.bodies = append(tr.bodies, b)
		resp.Body = b
	}
	return resp, err
}

func TestGetClosesBody(t *testing.T) {
	for _, name := range []string{"golang/go", "golang/nope", "acme/broken"} {
		c := api(t)
		tr := &transport{base: c.HTTP.Transport}
		c.HTTP.Transport = tr
		owner, repo, _ := strings.Cut(name, "/")
		c.Get(t.Context(), owner, repo)
		if len(tr.bodies) > 1 && strings.HasPrefix(tr.paths[0], "//") {
			t.Errorf("Get(%s) sent %d requests, want 1: the path %s began with //, and the server redirected it", name, len(tr.bodies), tr.paths[0])
		} else if len(tr.bodies) != 1 {
			t.Errorf("Get(%s) sent %d requests, want 1", name, len(tr.bodies))
		}
		for _, b := range tr.bodies {
			if !b.closed {
				t.Errorf("Get(%s) left the response body open, so its connection is never reused", name)
			}
		}
	}
}

// The context ends after Get has started its request, so checking it once at
// the top of Get is not enough.
func TestGetStopsWithContext(t *testing.T) {
	c := api(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c.HTTP.Transport = &transport{base: c.HTTP.Transport, before: func(req *http.Request) error {
		cancel()
		return req.Context().Err()
	}}
	if _, err := c.Get(ctx, "golang", "go"); !errors.Is(err, context.Canceled) {
		t.Errorf("Get with a context cancelled during the request = %v, want an error wrapping context.Canceled", err)
	}
}
