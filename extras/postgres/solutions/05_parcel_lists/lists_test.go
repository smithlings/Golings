package parcellists

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

// A year with 200,000 parcels, one every 157 seconds, oldest first. Shop 1 gets every fifth parcel. Shop
// 2 got one in eight until the end of January and then closed. Shop 3 gets one in fifty, all year. The rest
// goes to 3,000 small shops. UNLOGGED saves the disk the work of writing it all twice. After a crash such
// a table is empty.
//
// Twice a van reports 40 parcels at the same time, the highest id first. One van came on 17 June, and the 20th
// parcel of shop 1 is on the other.
const depot = `
	CREATE UNLOGGED TABLE parcels (
		id        bigint PRIMARY KEY,
		shop      int NOT NULL,
		label     text NOT NULL,
		delivered timestamptz NOT NULL
	);
	INSERT INTO parcels
	SELECT CASE WHEN n BETWEEN 92000 AND 92039 THEN 184039 - n WHEN n BETWEEN 199880 AND 199919 THEN 399799 - n ELSE n END,
		CASE WHEN n % 5 = 0 THEN 1 WHEN n % 8 = 1 AND n < 17000 THEN 2 WHEN n % 50 = 3 THEN 3 ELSE 10 + n % 2999 END,
		'parcel ' || n || ' ' || repeat('x', 40), timestamptz '2025-01-01 00:00:00Z' + interval '157 seconds'
			* CASE WHEN n BETWEEN 92000 AND 92039 THEN 92000 WHEN n BETWEEN 199880 AND 199919 THEN 199880 ELSE n END
	FROM generate_series(0, 199999) n;
	CREATE INDEX parcels_delivered ON parcels (delivered);`

const (
	extraRows = 1500 // a list may read this many rows more than it shows
	pages     = 200  // and this many pages of 8 kB
)

func TestLists(t *testing.T) {
	url := pgtest.New(t, depot)
	if strings.TrimSpace(Indexes) != "" {
		pgtest.Run(t, url, Indexes)
	}
	pgtest.Run(t, url, "VACUUM ANALYZE parcels") // Postgres does this by itself, but later

	var sent []pgx.TraceQueryStartData
	pool := pgtest.Pool(t, url, func(c *pgxpool.Config) {
		c.ConnConfig.Tracer = pgtest.Before(func(_ context.Context, sql string, args []any) {
			sent = append(sent, pgx.TraceQueryStartData{SQL: sql, Args: args})
		})
	})
	other := pgtest.Pool(t, url, func(c *pgxpool.Config) {
		// One process for each query makes the plans easier to read.
		c.ConnConfig.RuntimeParams["max_parallel_workers_per_gather"] = "0"
	})

	// check reports the first problem of a page. The others would have the same plan.
	check := func(what string, list func(ctx context.Context) ([]Parcel, error), want string, args ...any) (ok bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		sent = nil
		got, err := list(ctx)
		if err != nil {
			t.Errorf("%s: %v", what, err)
			return false
		}
		rows, _ := other.Query(ctx, "SELECT id, shop, label, delivered FROM parcels WHERE "+want, args...)
		expected, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Parcel])
		if err != nil {
			t.Fatal(err)
		}
		if problem := differ(got, expected); problem != "" {
			t.Errorf("%s: %s", what, problem)
			return false
		}
		var cost reading
		for _, s := range sent {
			cost.add(ctx, t, other, s)
		}
		if cost.rows > len(got)+extraRows || cost.pages > pages {
			t.Errorf("%s: to show %d parcels, Postgres read %d rows and %d pages, want at most %d rows and %d pages. Its plan:\n\n%s",
				what, len(got), cost.rows, cost.pages, len(got)+extraRows, pages, cost.plan)
			return false
		}
		return true
	}

	for _, day := range []string{"2025-01-01", "2025-06-17", "2025-12-29", "2024-12-31", "2026-02-01"} {
		start, err := time.Parse(time.DateOnly, day)
		if err != nil {
			t.Fatal(err)
		}
		if !check("Day("+day+")", func(ctx context.Context) ([]Parcel, error) { return Day(ctx, pool, start) },
			"delivered >= $1 AND delivered < $1 + interval '1 day' ORDER BY delivered, id", start) {
			break
		}
	}
	for _, shop := range []struct {
		number int
		what   string
	}{{1, "gets every fifth parcel"}, {2, "closed in January"}, {3, "gets one parcel in fifty"}, {77, "is a small shop"}, {5, "does not exist"}} {
		if !check(fmt.Sprintf("Latest(%d), which %s", shop.number, shop.what),
			func(ctx context.Context) ([]Parcel, error) { return Latest(ctx, pool, shop.number) },
			"shop = $1 ORDER BY delivered DESC, id DESC LIMIT 20", shop.number) {
			break
		}
	}
	if n := pool.Stat().AcquiredConns(); n != 0 {
		t.Errorf("%d connection(s) still in use after all lists", n)
	}
}

func differ(got, want []Parcel) string {
	if len(got) != len(want) {
		return fmt.Sprintf("%d parcels, want %d", len(got), len(want))
	}
	for i := range got {
		g, w := got[i], want[i]
		if g.ID != w.ID || g.Shop != w.Shop || g.Label != w.Label || !g.Delivered.Equal(w.Delivered) {
			return fmt.Sprintf("line %d is parcel %d of shop %d, delivered %v, want parcel %d of shop %d, delivered %v",
				i+1, g.ID, g.Shop, g.Delivered.UTC(), w.ID, w.Shop, w.Delivered.UTC())
		}
	}
	return ""
}

// reading is what Postgres read for a list, from EXPLAIN ANALYZE.
type reading struct {
	rows, pages int
	plan        string // as a person reads it
}

type node struct {
	Table     string  `json:"Relation Name"`
	Rows      float64 `json:"Actual Rows"`
	Loops     float64 `json:"Actual Loops"`
	Filtered  float64 `json:"Rows Removed by Filter"`
	Rechecked float64 `json:"Rows Removed by Index Recheck"`
	Hit       int     `json:"Shared Hit Blocks"` // with those of the nodes below
	Read      int     `json:"Shared Read Blocks"`
	Plans     []node
}

func (n node) rowsRead() int {
	sum := 0
	if n.Table != "" {
		sum = int((n.Rows + n.Filtered + n.Rechecked) * n.Loops)
	}
	for _, below := range n.Plans {
		sum += below.rowsRead()
	}
	return sum
}

func (r *reading) add(ctx context.Context, t *testing.T, pool *pgxpool.Pool, s pgx.TraceQueryStartData) {
	t.Helper()
	if word, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(s.SQL)), " "); word == "begin" || word == "commit" || word == "rollback" {
		return
	}
	var data []byte
	if err := pool.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+s.SQL, s.Args...).Scan(&data); err != nil {
		t.Fatalf("EXPLAIN %s: %v", s.SQL, err)
	}
	var top []struct{ Plan node }
	if err := json.Unmarshal(data, &top); err != nil {
		t.Fatal(err)
	}
	r.rows += top[0].Plan.rowsRead()
	r.pages += top[0].Plan.Hit + top[0].Plan.Read
	rows, _ := pool.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS OFF) "+s.SQL, s.Args...)
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	r.plan += strings.Join(lines, "\n") + "\n"
}
