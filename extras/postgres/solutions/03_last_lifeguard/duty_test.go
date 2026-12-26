package lifeguard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

const saturday, sunday = "2026-07-04", "2026-07-05"

const duty = `
	CREATE TABLE duty (
		day    date NOT NULL,
		guard  text NOT NULL,
		coming boolean NOT NULL DEFAULT true,
		PRIMARY KEY (day, guard)
	);`

// The test starts this program a second time to be the other app, see otherApp.
func TestMain(m *testing.M) {
	if url := os.Getenv("OTHER_APP"); url != "" {
		pool, err := pgxpool.New(context.Background(), url)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			err = SignOff(ctx, pool, saturday, "ben")
		}
		fmt.Print(answer(err))
		return
	}
	pgtest.Main(m)
}

func answer(err error) string {
	switch {
	case err == nil:
		return "yes"
	case errors.Is(err, ErrLast):
		return "ErrLast"
	}
	return fmt.Sprintf("the error %q", err)
}

func limit(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func coming(t *testing.T, pool *pgxpool.Pool, day string) string {
	t.Helper()
	var guards string
	err := pool.QueryRow(t.Context(), "SELECT coalesce(string_agg(guard, ' ' ORDER BY guard), '') FROM duty WHERE day = $1 AND coming", day).Scan(&guards)
	if err != nil {
		t.Fatal(err)
	}
	return guards
}

func TestSignOff(t *testing.T) {
	pool := pgtest.Pool(t, pgtest.New(t, duty+"INSERT INTO duty VALUES ('2026-07-04', 'ada'), ('2026-07-04', 'ben'), ('2026-07-04', 'cem'), ('2026-07-05', 'ada')"), nil)
	for _, tt := range []struct {
		day, guard string
		want       error
		left       string
	}{
		{saturday, "ada", nil, "ben cem"},
		{saturday, "ada", ErrNotOnDuty, "ben cem"},
		{saturday, "dee", ErrNotOnDuty, "ben cem"},
		{sunday, "ada", ErrLast, "ada"},
		{sunday, "ben", ErrNotOnDuty, "ada"},
		{saturday, "ben", nil, "cem"},
		{saturday, "ben", ErrNotOnDuty, "cem"},
		{saturday, "cem", ErrLast, "cem"},
		{"2026-07-06", "ada", ErrNotOnDuty, ""},
	} {
		if err := SignOff(limit(t), pool, tt.day, tt.guard); !errors.Is(err, tt.want) {
			t.Errorf("SignOff(%s, %s) = %v, want %v", tt.day, tt.guard, err, tt.want)
		}
		if got := coming(t, pool, tt.day); got != tt.left {
			t.Fatalf("after SignOff(%s, %s) the guards who come are %q, want %q", tt.day, tt.guard, got, tt.left)
		}
	}
	if n := pool.Stat().AcquiredConns(); n != 0 {
		t.Errorf("%d connection(s) still in use after SignOff", n)
	}
}

// While ada signs off here, ben does the same in another program, just before one of the
// statements that SignOff sends for ada. Each statement has its turn.
func TestTwoAppsAtTheSameTime(t *testing.T) {
	for n := 1; ; n++ {
		url := pgtest.New(t, duty+"INSERT INTO duty VALUES ('2026-07-04', 'ada'), ('2026-07-04', 'ben')")
		watch := pgtest.Pool(t, url, nil)
		seen, ben := 0, func() string { return "" }
		pool := pgtest.Pool(t, url, func(c *pgxpool.Config) {
			c.ConnConfig.Tracer = pgtest.Before(func(context.Context, string, []any) {
				if seen++; seen == n {
					ben = otherApp(t, watch, url)
				}
			})
		})
		ada := answer(SignOff(limit(t), pool, saturday, "ada"))
		if seen < n {
			return // SignOff sends fewer statements than that
		}
		toBen := ben()
		left := coming(t, watch, saturday)
		if left == "" {
			t.Fatalf("ada and ben were the only guards, and both signed off at the same time. The app told ada %s and ben %s, and now nobody comes", ada, toBen)
		}
		if ada != "yes" && toBen != "yes" || ada != "ErrLast" && toBen != "ErrLast" {
			t.Fatalf("ada and ben signed off at the same time, and the app told ada %s and ben %s, want yes for one of them and ErrLast for the other", ada, toBen)
		}
	}
}

// otherApp starts a second program that calls SignOff for ben. It returns when that program is
// ready, or when it waits for a lock that somebody here holds. The result gives ben's answer.
func otherApp(t *testing.T, watch *pgxpool.Pool, url string) func() string {
	t.Helper()
	var out bytes.Buffer
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = append(os.Environ(), "OTHER_APP="+url+"&application_name=other_app")
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); cmd.Wait() }()
	for waits := false; !waits; {
		select {
		case <-done:
			waits = true
		case <-time.After(10 * time.Millisecond):
			err := watch.QueryRow(t.Context(), "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE application_name = 'other_app' AND wait_event_type = 'Lock')").Scan(&waits)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	return func() string {
		<-done
		return strings.TrimSpace(out.String())
	}
}

func TestAllAtOnce(t *testing.T) {
	const guards = 8
	pool := pgtest.Pool(t, pgtest.New(t, duty), nil)
	if _, err := pool.Exec(t.Context(), "INSERT INTO duty SELECT d, 'guard ' || g FROM unnest(ARRAY['2026-07-04', '2026-07-05']::date[]) d, generate_series(1, $1) g", guards); err != nil {
		t.Fatal(err)
	}
	ctx := limit(t)
	answers := make([]string, guards)
	var wg sync.WaitGroup
	for i := range guards {
		wg.Go(func() { answers[i] = answer(SignOff(ctx, pool, saturday, fmt.Sprint("guard ", i+1))) })
	}
	wg.Go(func() {
		if err := SignOff(ctx, pool, sunday, "guard 1"); err != nil {
			t.Errorf("on Sunday one of %d guards signed off, and SignOff returned %v", guards, err)
		}
	})
	wg.Wait()
	yes, last := 0, 0
	for _, a := range answers {
		switch a {
		case "yes":
			yes++
		case "ErrLast":
			last++
		default:
			t.Errorf("a guard got %s, want yes or ErrLast", a)
		}
	}
	if left := coming(t, pool, saturday); yes != guards-1 || last != 1 || left == "" {
		t.Errorf("all %d guards signed off at once: %d got yes and %d ErrLast, and %q still come, want %d, 1 and one guard", guards, yes, last, left, guards-1)
	}
}

// refusing makes Postgres refuse each UPDATE of the table with a code, the first times or always.
// The sequence counts the tries, because a rollback does not turn it back.
func refusing(t *testing.T, code string, times int) *pgxpool.Pool {
	t.Helper()
	return pgtest.Pool(t, pgtest.New(t, duty+fmt.Sprintf(`
		INSERT INTO duty VALUES ('2026-07-04', 'ada'), ('2026-07-04', 'ben');
		CREATE SEQUENCE tries;
		CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF nextval('tries') <= %d THEN
				RAISE EXCEPTION 'made up by the test' USING ERRCODE = '%s';
			END IF;
			RETURN NEW;
		END $$;
		CREATE TRIGGER refuse BEFORE UPDATE ON duty FOR EACH ROW EXECUTE FUNCTION refuse();`, times, code)), nil)
}

func TestStoppedByPostgres(t *testing.T) {
	for _, code := range []string{"40001", "40P01"} {
		pool := refusing(t, code, 6)
		if err := SignOff(limit(t), pool, saturday, "ada"); err != nil {
			t.Errorf("Postgres stopped the transaction six times with %s, and SignOff returned %v, want it to try again", code, err)
			continue
		}
		if got := coming(t, pool, saturday); got != "ben" {
			t.Errorf("after SignOff for ada the guards who come are %q, want ben", got)
		}
	}
}

func TestAnotherErrorIsTriedOnce(t *testing.T) {
	pool := refusing(t, "P0001", 1_000_000)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := SignOff(ctx, pool, saturday, "ada")
	if err == nil || !strings.Contains(err.Error(), "P0001") {
		t.Errorf("the database refused with P0001, and SignOff returned %v, want that error", err)
	}
	var tries int
	if err := pool.QueryRow(t.Context(), "SELECT last_value FROM tries").Scan(&tries); err != nil {
		t.Fatal(err)
	}
	if tries != 1 {
		t.Errorf("the database refused with P0001, and SignOff tried %d times, want once: this error does not go away", tries)
	}
}

func TestContextEndsTheTries(t *testing.T) {
	pool := refusing(t, "40001", 1_000_000)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- SignOff(ctx, pool, saturday, "ada") }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Postgres stopped every try until ctx ended, and SignOff returned %v, want an error wrapping context.DeadlineExceeded", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("ctx ended after 2 seconds, and SignOff was still trying 13 seconds later")
	}
	// The pool closes a connection whose context has ended in the background.
	for end := time.Now().Add(5 * time.Second); pool.Stat().AcquiredConns() != 0 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if n := pool.Stat().AcquiredConns(); n != 0 {
		t.Errorf("%d connection(s) still in use after SignOff", n)
	}
}
