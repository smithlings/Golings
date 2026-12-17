package ratelimit

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"errors"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// quiet is a logger that drops everything, so test output stays readable.
var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// get sends one request from addr through h and returns the response.
func get(h http.Handler, addr string) *http.Response {
	req := httptest.NewRequest("GET", "/v1/orders", nil)
	req.RemoteAddr = addr + ":51234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func TestMiddlewareWithZeroLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// How the team that adopted the package uses it: a zero Limiter
		// inside their own server struct.
		var srv struct {
			name    string
			limiter Limiter
		}
		m := Middleware{Limiter: &srv.limiter, Logger: quiet}
		h := m.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "ok")
		}))

		const client = "203.0.113.7"
		for i := range DefaultRate {
			if res := get(h, client); res.StatusCode != http.StatusOK {
				t.Fatalf("request %d of %d from a new client got %d, want 200. A zero Limiter must allow DefaultRate requests at once, and this one allows fewer. Middleware only passes on what Take decides, so find out what rate and burst Take uses when Rate and Burst are zero", i+1, DefaultRate, res.StatusCode)
			}
		}
		res := get(h, client)
		switch res.StatusCode {
		case http.StatusTooManyRequests:
		case http.StatusInternalServerError:
			t.Fatalf("request %d from the same client got 500, want 429. Middleware answers 429 only when errors.Is(err, ErrLimited) holds, so Take's error does not match ErrLimited. Look at how Take builds it: an error formatted with %%v keeps the text of ErrLimited but not the link to it", DefaultRate+1)
		default:
			t.Fatalf("request %d from the same client got %d, want 429", DefaultRate+1, res.StatusCode)
		}
		if got := res.Header.Get("Retry-After"); got != "1" {
			t.Errorf("Retry-After = %q, want \"1\": at DefaultRate a token comes back within a second", got)
		}
		if res := get(h, "198.51.100.4"); res.StatusCode != http.StatusOK {
			t.Errorf("another client got %d, want 200: each client has its own budget", res.StatusCode)
		}
		time.Sleep(time.Second / DefaultRate) // fake time inside synctest
		if res := get(h, client); res.StatusCode != http.StatusOK {
			t.Errorf("after one token's worth of time the client got %d, want 200", res.StatusCode)
		}
	})
}

func TestZeroLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var lim Limiter
		ok := 0
		for range 50 {
			if lim.Take("203.0.113.7") == nil {
				ok++
			}
		}
		if ok != DefaultRate {
			t.Errorf("zero Limiter let %d of 50 Takes through at once, want DefaultRate (%d): zero Rate means DefaultRate, and zero Burst means the rate", ok, DefaultRate)
		}
	})
}

func TestBurstDefaultsToRate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lim := Limiter{Rate: 3}
		ok := 0
		for range 10 {
			if lim.Take("api-key-42") == nil {
				ok++
			}
		}
		if ok != 3 {
			t.Errorf("Limiter{Rate: 3} let %d through at once, want 3", ok)
		}
	})
}

func TestLimitedError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lim := Limiter{Rate: 1}
		lim.Take("198.51.100.4")
		err := lim.Take("198.51.100.4")
		if !errors.Is(err, ErrLimited) {
			t.Fatalf("second Take = %v, want an error that errors.Is matches to ErrLimited: wrap the sentinel with %%w", err)
		}
		if !strings.Contains(err.Error(), "198.51.100.4") {
			t.Errorf("error %q does not name the key", err)
		}
	})
}

func TestConcurrentTake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lim := Limiter{Rate: 20}
		var ok atomic.Int64
		var wg sync.WaitGroup
		for i := range 100 {
			wg.Go(func() {
				key := []string{"a", "b"}[i%2]
				if lim.Take(key) == nil {
					ok.Add(1)
				}
			})
		}
		wg.Wait()
		if got := ok.Load(); got != 40 {
			t.Errorf("100 concurrent Takes on 2 keys at rate 20: %d allowed, want 40", got)
		}
	})
}

func TestSweep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lim := Limiter{Rate: 2}
		lim.Take("a")
		lim.Take("b")
		lim.Take("b")
		time.Sleep(time.Second / 2) // fake time inside synctest
		if n := lim.Sweep(); n != 1 {
			t.Errorf("Sweep after 0.5s forgot %d keys, want 1: only a is full again", n)
		}
	})
}

func TestClientKey(t *testing.T) {
	proxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	tests := []struct {
		name, remote, xff, want string
	}{
		{"direct client", "203.0.113.7:4000", "", "203.0.113.7"},
		{"direct client writes the header itself", "203.0.113.7:4000", "192.0.2.1", "203.0.113.7"},
		{"behind one proxy", "10.0.0.5:4000", "203.0.113.7", "203.0.113.7"},
		{"behind two proxies", "10.0.0.5:4000", "203.0.113.7, 10.0.0.9", "203.0.113.7"},
		{"client forged the left of the header", "10.0.0.5:4000", "192.0.2.1, 203.0.113.7", "203.0.113.7"},
		{"IPv6 client", "[2001:db8::1]:4000", "", "2001:db8::1"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = tt.remote
		if tt.xff != "" {
			req.Header.Set("X-Forwarded-For", tt.xff)
		}
		if got := clientKey(req, proxies); got != tt.want {
			t.Errorf("%s: clientKey = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// parseDoc reads the package's non-test files the way go doc does.
func parseDoc(t *testing.T) *doc.Package {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, "example.com/ratelimit")
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func TestPackageDoc(t *testing.T) {
	pkg := parseDoc(t)
	if first, _, _ := strings.Cut(pkg.Doc, "\n"); !strings.HasPrefix(first, "Package ratelimit ") {
		t.Errorf("package doc starts %q, want \"Package ratelimit ...\" directly above the package clause in doc.go", first)
	}
}

func TestExportedSurface(t *testing.T) {
	pkg := parseDoc(t)
	var got []string
	for _, v := range slices.Concat(pkg.Consts, pkg.Vars) {
		got = append(got, v.Names...)
	}
	for _, fn := range pkg.Funcs {
		got = append(got, fn.Name)
	}
	for _, ty := range pkg.Types {
		got = append(got, ty.Name)
		for _, m := range ty.Methods {
			got = append(got, ty.Name+"."+m.Name)
		}
		for _, fn := range ty.Funcs {
			got = append(got, fn.Name)
		}
	}
	slices.Sort(got)
	want := []string{"DefaultRate", "ErrLimited", "Limiter", "Limiter.Sweep", "Limiter.Take", "Middleware", "Middleware.Wrap"}
	if !slices.Equal(got, want) {
		t.Errorf("the package exports %v, want %v: callers already depend on exactly these", got, want)
	}
}
