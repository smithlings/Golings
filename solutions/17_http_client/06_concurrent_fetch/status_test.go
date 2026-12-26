package status

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestCheckAll(t *testing.T) { synctest.Test(t, testCheckAll) }

// testCheckAll runs on synctest's fake clock, so the times are exact.
func testCheckAll(t *testing.T) {
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
		}
	}))

	paths := []string{"/a", "/missing", "/b", "/c", "/d"}
	var urls []string
	for _, p := range paths {
		urls = append(urls, "http://status.invalid"+p)
	}

	start := time.Now()
	results := CheckAll(t.Context(), srv.Client(), urls)
	elapsed := time.Since(start)

	if len(results) != len(urls) {
		t.Fatalf("got %d results, want %d", len(results), len(urls))
	}
	for i, r := range results {
		want := http.StatusOK
		if paths[i] == "/missing" {
			want = http.StatusNotFound
		}
		if r.URL != urls[i] || r.Status != want || r.Err != nil {
			t.Errorf("result %d = %+v, want %s with status %d, in input order", i, r, urls[i], want)
		}
	}
	if elapsed != 300*time.Millisecond {
		t.Errorf("5 calls of 300ms took %v, want 300ms in total: all five should be in flight at once", elapsed)
	}
}
