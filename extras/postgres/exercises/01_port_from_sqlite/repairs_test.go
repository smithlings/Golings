package repairs

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

const table = `CREATE TABLE repairs (
	id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	item    text        NOT NULL,
	parts   text[]      NOT NULL,
	brought timestamptz NOT NULL
)`

var noon = time.Date(2026, 3, 14, 12, 0, 0, 123456000, time.FixedZone("Lisbon", 0))

func limit(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func add(t *testing.T, ctx context.Context, pool *pgxpool.Pool, item string, parts []string, brought time.Time) int64 {
	t.Helper()
	id, err := Add(ctx, pool, item, parts, brought)
	if err != nil {
		t.Fatalf("Add(%q, %q): %v", item, parts, err)
	}
	return id
}

func TestAddAndFind(t *testing.T) {
	pool, ctx := pgtest.Pool(t, pgtest.New(t, table), nil), limit(t)
	want := []Repair{
		{Item: "toaster", Parts: []string{"fuse"}, Brought: noon.Add(-time.Hour)},
		{Item: "O'Neill's lamp", Parts: []string{"screw, M4", "cable", `plug "UK"`, ""}, Brought: noon},
		{Item: "radio", Brought: noon},
		{Item: "clock", Parts: []string{}, Brought: noon.In(time.FixedZone("Tokyo", 9*3600)).Add(time.Microsecond)},
	}
	ids := make([]int64, len(want))
	for _, i := range []int{1, 2, 3, 0} { // the oldest is added last
		ids[i] = add(t, ctx, pool, want[i].Item, want[i].Parts, want[i].Brought)
		want[i].ID = ids[i]
	}
	add(t, ctx, pool, "kettle", []string{"lid"}, noon)

	// Turned round, with one id twice and one that nobody has.
	got, err := Find(ctx, pool, []int64{ids[3], ids[2], ids[1], ids[0], ids[1], 4711})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("Find returned %d repairs, want %d:\n%v", len(got), len(want), got)
	}
	for i, r := range got {
		w := want[i]
		if r.ID != w.ID || r.Item != w.Item {
			t.Fatalf("repair %d in the list is %d, %q, want %d, %q", i+1, r.ID, r.Item, w.ID, w.Item)
		}
		if !slices.Equal(r.Parts, w.Parts) {
			t.Errorf("the %s was stored with the parts %q and came back with %q", w.Item, w.Parts, r.Parts)
		}
		if !r.Brought.Equal(w.Brought) {
			t.Errorf("the %s was brought at %v and came back with %v", w.Item, w.Brought.UTC(), r.Brought.UTC())
		}
	}
}

// Before each statement of Add but the first, the other desk adds a repair, unless Add has locked
// the table.
func TestTheOtherDesk(t *testing.T) {
	url, ctx := pgtest.New(t, table), limit(t)
	statements := 0
	ours := pgtest.Pool(t, url, func(c *pgxpool.Config) {
		c.ConnConfig.Tracer = pgtest.Before(func(context.Context, string, []any) {
			if statements++; statements > 1 {
				if _, err := pgtest.RunUnlessLocked(ctx, url, "INSERT INTO repairs (item, parts, brought) VALUES ('from the other desk', '{}', now())"); err != nil {
					t.Errorf("the other desk: %v", err)
				}
			}
		})
	})
	id := add(t, ctx, ours, "toaster", []string{"fuse"}, noon)
	var item string
	if err := pgtest.Pool(t, url, nil).QueryRow(ctx, "SELECT item FROM repairs WHERE id = $1", id).Scan(&item); err != nil {
		t.Fatalf("Add returned the id %d, and there is no such repair: %v", id, err)
	}
	if item != "toaster" {
		t.Errorf("Add stored a toaster and returned the id %d, which belongs to %q", id, item)
	}
}

func TestFindEmptyList(t *testing.T) {
	pool, ctx := pgtest.Pool(t, pgtest.New(t, table), nil), limit(t)
	add(t, ctx, pool, "toaster", nil, noon)
	for _, ids := range [][]int64{nil, {}} {
		if got, err := Find(ctx, pool, ids); err != nil || len(got) != 0 {
			t.Errorf("Find with an empty list returned %v, %v, want no repair and no error", got, err)
		}
	}
}

func TestFindManyIDs(t *testing.T) {
	pool, ctx := pgtest.Pool(t, pgtest.New(t, table), nil), limit(t)
	id := add(t, ctx, pool, "toaster", nil, noon)
	ids := make([]int64, 70_000)
	for i := range ids {
		ids[i] = id + int64(i)
	}
	got, err := Find(ctx, pool, ids)
	if err != nil {
		t.Fatalf("Find with %d ids: %v", len(ids), err)
	}
	if len(got) != 1 {
		t.Errorf("Find with %d ids returned %d repairs, want the only one there is", len(ids), len(got))
	}
}

// Ten callers share two connections.
func TestASmallPool(t *testing.T) {
	pool := pgtest.Pool(t, pgtest.New(t, table), func(c *pgxpool.Config) { c.MaxConns = 2 })
	ctx := limit(t)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			item := fmt.Sprint("lamp ", i)
			id, err := Add(ctx, pool, item, nil, noon)
			if err != nil {
				t.Errorf("ten desks share two connections, and Add returned %v", err)
				return
			}
			if got, err := Find(ctx, pool, []int64{id}); err != nil || len(got) != 1 || got[0].Item != item {
				t.Errorf("ten desks share two connections, and Find(%d) returned %v, %v, want %q", id, got, err, item)
			}
		})
	}
	wg.Wait()
	if n := pool.Stat().AcquiredConns(); n != 0 {
		t.Errorf("%d connection(s) still in use after every call returned", n)
	}
}

func TestErrors(t *testing.T) {
	pool := pgtest.Pool(t, pgtest.New(t, "CREATE TABLE other (id int)"), nil)
	if id, err := Add(limit(t), pool, "toaster", nil, noon); err == nil {
		t.Errorf("there is no table repairs, and Add returned the id %d and no error", id)
	}
	if got, err := Find(limit(t), pool, []int64{1}); err == nil {
		t.Errorf("there is no table repairs, and Find returned %v and no error", got)
	}
}
