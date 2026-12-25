package clubimport

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

// Ada is a member already.
const club = `
	CREATE TABLE members (
		card int  CONSTRAINT one_member_per_card UNIQUE,
		name text CONSTRAINT name_given CHECK (name <> '')
	);
	INSERT INTO members VALUES (1, 'Ada');`

// onlyAda fails when there is anybody else.
const onlyAda = "SELECT 1 / (CASE WHEN count(*) = 1 THEN 1 ELSE 0 END) FROM members"

const card, name = "one_member_per_card", "name_given"

func limit(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func members(t *testing.T, pool *pgxpool.Pool) []Member {
	t.Helper()
	rows, _ := pool.Query(t.Context(), "SELECT card, name FROM members ORDER BY card")
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestImport(t *testing.T) {
	for _, tt := range []struct {
		what    string
		list    []Member
		refused []Refused
		stored  []Member
	}{
		{"every row is good", []Member{{2, "Ben"}, {3, "Cem"}}, nil, []Member{{1, "Ada"}, {2, "Ben"}, {3, "Cem"}}},
		{"the card in line 2 is taken", []Member{{2, "Ben"}, {1, "Cem"}, {3, "Dee"}},
			[]Refused{{2, card}}, []Member{{1, "Ada"}, {2, "Ben"}, {3, "Dee"}}},
		{"the name in line 2 is missing", []Member{{2, "Ben"}, {3, ""}, {4, "Dee"}},
			[]Refused{{2, name}}, []Member{{1, "Ada"}, {2, "Ben"}, {4, "Dee"}}},
		{"lines 1, 2, 4 and 5 are bad", []Member{{1, "Ben"}, {3, ""}, {3, "Dee"}, {3, "Eli"}, {4, ""}},
			[]Refused{{1, card}, {2, name}, {4, card}, {5, name}}, []Member{{1, "Ada"}, {3, "Dee"}}},
		{"every row is bad", []Member{{1, "Ben"}, {1, "Cem"}}, []Refused{{1, card}, {2, card}}, []Member{{1, "Ada"}}},
		{"the list is empty", nil, nil, []Member{{1, "Ada"}}},
	} {
		t.Run(tt.what, func(t *testing.T) {
			pool := pgtest.Pool(t, pgtest.New(t, club), nil)
			refused, err := Import(limit(t), pool, tt.list)
			if err != nil {
				t.Fatalf("Import(%v): %v", tt.list, err)
			}
			if !slices.Equal(refused, tt.refused) {
				t.Errorf("Import(%v) refused %v, want %v", tt.list, refused, tt.refused)
			}
			if got := members(t, pool); !slices.Equal(got, tt.stored) {
				t.Errorf("after Import(%v) the club has %v, want %v", tt.list, got, tt.stored)
			}
			if n := pool.Stat().AcquiredConns(); n != 0 {
				t.Errorf("%d connection(s) still in use after Import", n)
			}
		})
	}
}

// Another office gives away the card 3 just before the first INSERT of the import. If the import
// has locked the table, the office has to wait, and Cem gets the card.
func TestAnotherOffice(t *testing.T) {
	url := pgtest.New(t, club)
	var once sync.Once
	waited := false
	var office error
	pool := pgtest.Pool(t, url, func(c *pgxpool.Config) {
		c.ConnConfig.Tracer = pgtest.Before(func(_ context.Context, sql string, _ []any) {
			if strings.Contains(strings.ToLower(sql), "insert") {
				once.Do(func() {
					waited, office = pgtest.RunUnlessLocked(t.Context(), url, "INSERT INTO members VALUES (3, 'Zoe')")
				})
			}
		})
	})
	refused, err := Import(limit(t), pool, []Member{{2, "Ben"}, {3, "Cem"}, {4, "Dee"}})
	if err != nil {
		t.Fatalf("another office wanted the card of line 2 while the import ran, and Import returned %v", err)
	}
	if waited {
		want := []Member{{1, "Ada"}, {2, "Ben"}, {3, "Cem"}, {4, "Dee"}}
		if got := members(t, pool); len(refused) != 0 || !slices.Equal(got, want) {
			t.Errorf("the import kept another office from adding a member. Import refused %v, and the club has %v, want nobody refused and %v", refused, got, want)
		}
		return
	}
	if office != nil {
		t.Fatal(office)
	}
	want := []Member{{1, "Ada"}, {2, "Ben"}, {3, "Zoe"}, {4, "Dee"}}
	if got := members(t, pool); !slices.Equal(refused, []Refused{{2, card}}) || !slices.Equal(got, want) {
		t.Errorf("another office gave away the card of line 2 while the import ran. Import refused %v, and the club has %v, want line 2 refused and %v", refused, got, want)
	}
}

// No constraint has to do with this error: a text in Postgres cannot hold the byte 0.
func TestAnotherError(t *testing.T) {
	pool := pgtest.Pool(t, pgtest.New(t, club), nil)
	refused, err := Import(limit(t), pool, []Member{{2, "Ben"}, {1, "Cem"}, {3, "D\x00e"}, {4, "Eli"}})
	if err == nil {
		t.Errorf("line 3 failed with an error that is no constraint, and Import returned %v and no error", refused)
	}
	if got := members(t, pool); !slices.Equal(got, []Member{{1, "Ada"}}) {
		t.Errorf("Import failed at line 3, and the club has %v, want only Ada as before", got)
	}
}

// The program stops before one of the statements. Each one has its turn.
func TestAllOrNothing(t *testing.T) {
	list := []Member{{2, "Ben"}, {1, "Cem"}, {3, "Dee"}}
	if _, err := Import(limit(t), pgtest.Pool(t, pgtest.New(t, club), nil), list); err != nil {
		t.Skip("Import fails without a stop too, see TestImport")
	}
	for n := 1; ; n++ {
		if n > 200 {
			t.Fatal("Import sends more than 200 statements for 3 members")
		}
		url := pgtest.New(t, club)
		office := pgtest.Pool(t, url, nil)
		ctx, cancel := context.WithCancel(limit(t))
		seen := 0
		pool := pgtest.Pool(t, url, func(c *pgxpool.Config) {
			c.ConnConfig.Tracer = pgtest.Before(func(context.Context, string, []any) {
				// An import that has locked the table shows nothing either.
				if _, err := pgtest.RunUnlessLocked(t.Context(), url, onlyAda); err != nil {
					t.Errorf("Import is not ready, and the office sees some of its members: %v", err)
				}
				if seen++; seen == n {
					cancel()
				}
			})
		})
		_, err := Import(ctx, pool, list)
		stopped := seen >= n
		cancel()
		if t.Failed() {
			return
		}
		if !stopped {
			if err != nil {
				t.Errorf("Import(%v): %v", list, err)
			}
			return
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ctx ended before statement %d, and Import returned %v, want an error wrapping context.Canceled", n, err)
		}
		if got := members(t, office); len(got) != 1 {
			t.Fatalf("ctx ended before statement %d, and the club has %v, want only Ada as before", n, got)
		}
	}
}
