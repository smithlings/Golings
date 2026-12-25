package c01

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	_ "modernc.org/sqlite"
)

type Site struct{ db *sql.DB }

func (s *Site) childOf(r *http.Request) string { return r.Header.Get("Child") }

func TestTwentyAndNoMore(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "school.db")+"?_pragma=busy_timeout(20000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE members (club TEXT, child TEXT, PRIMARY KEY (club, child))`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /clubs/{club}", (&Site{db}).JoinClub)
	var mu sync.Mutex
	codes := map[int]int{}
	var wg sync.WaitGroup
	for i := range 30 {
		for range 2 {
			wg.Go(func() {
				r := httptest.NewRequest("POST", "/clubs/pottery", nil)
				r.Header.Set("Child", string(rune('A'+i)))
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				mu.Lock()
				defer mu.Unlock()
				codes[w.Code]++
			})
		}
	}
	wg.Wait()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM members`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 20 || codes[303] != 40 || codes[409] != 20 {
		t.Errorf("%d members, answers %v; want 20, and 40 times 303, 20 times 409", n, codes)
	}
}
