package busyorders

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

// An index on 40 million rows takes minutes. Here digits makes it slow: when Migrate builds the index, digits
// waits as long as the test holds the lock 1. For everybody else it is quick.
const shop = `
	CREATE TABLE orders (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, phone text NOT NULL, cents int NOT NULL);
	CREATE FUNCTION digits(phone text) RETURNS text LANGUAGE plpgsql IMMUTABLE AS $$
	BEGIN
		IF current_setting('application_name') = 'migrate' THEN
			PERFORM pg_advisory_xact_lock_shared(1);
		END IF;
		RETURN regexp_replace(phone, '\D', '', 'g');
	END $$;
	INSERT INTO orders (phone, cents) VALUES ('+44 20 7946-0958', 1200), ('020 7946 0123', 350);`

// patience is how long a customer waits here, on a computer that may be slow. longestQueue is
// measured by the server, and a slow computer cannot make it longer.
const (
	patience     = 5 * time.Second
	longestQueue = 2 * time.Second // Migrate may take about one
)

// place is the test's view of one shop.
type place struct {
	t         *testing.T
	pool      *pgxpool.Pool // for Migrate
	customers *pgxpool.Pool
	building  *pgx.Conn     // holds the lock 1 while the index should not get ready
	before    pgtest.Before // sees each statement of Migrate first
	tries     atomic.Int32  // how often Migrate wanted to change or lock the table
}

var wantsTable = regexp.MustCompile(`(?i)\balter\s+table\b|\block\b`)

func open(t *testing.T, schema string) *place {
	t.Helper()
	url := pgtest.New(t, schema)
	p := &place{t: t, customers: pgtest.Pool(t, url, nil), before: func(context.Context, string, []any) {}}
	p.pool = pgtest.Pool(t, url, func(c *pgxpool.Config) {
		c.ConnConfig.RuntimeParams["application_name"] = "migrate"
		c.ConnConfig.Tracer = pgtest.Before(func(ctx context.Context, sql string, args []any) {
			if wantsTable.MatchString(sql) {
				p.tries.Add(1)
			}
			p.before(ctx, sql, args)
		})
	})
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	p.building = conn
	return p
}

func (p *place) do(conn interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, sql string) (result string) {
	p.t.Helper()
	if err := conn.QueryRow(p.t.Context(), "SELECT coalesce(("+sql+")::text, '')").Scan(&result); err != nil {
		p.t.Fatalf("%s: %v", sql, err)
	}
	return result
}

func (p *place) slowIndex()  { p.t.Helper(); p.do(p.building, "SELECT pg_advisory_lock(1)") }
func (p *place) quickIndex() { p.t.Helper(); p.do(p.building, "SELECT pg_advisory_unlock(1)") }

// migration is one call of Migrate. err counts once ready is closed.
type migration struct {
	ready chan struct{}
	err   error
}

// start runs Migrate in the background.
func (p *place) start(ctx context.Context) *migration {
	m := &migration{ready: make(chan struct{})}
	go func() {
		defer close(m.ready)
		m.err = Migrate(ctx, p.pool)
	}()
	return m
}

func (p *place) limit(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(p.t.Context(), d)
}

// until waits for a condition in SQL, or until Migrate is ready. It returns false in the second case.
func (p *place) until(m *migration, condition string) bool {
	p.t.Helper()
	return p.untilOr(m, condition, func() bool { return false })
}

// untilOr is until with a second condition in Go.
func (p *place) untilOr(m *migration, condition string, or func() bool) bool {
	p.t.Helper()
	for range 2000 {
		if or() || p.do(p.customers, "SELECT "+condition) == "true" {
			return true
		}
		select {
		case <-m.ready:
			if m.err != nil {
				p.t.Fatalf("Migrate: %v", m.err)
			}
			return false
		case <-time.After(10 * time.Millisecond):
		}
	}
	p.t.Fatal("Migrate has not come to the next step in 20 seconds")
	return false
}

const (
	buildsIndex = `EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND application_name = 'migrate' AND wait_event = 'advisory')`
	waits       = `EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND application_name = 'migrate' AND wait_event_type = 'Lock')`
)

// customer reads, places and changes an order.
func (p *place) customer(when string, onlyRead bool) {
	p.t.Helper()
	for _, step := range []struct{ what, sql string }{
		{"look at an order", "SELECT cents FROM orders WHERE id = 1"},
		{"place an order", "INSERT INTO orders (phone, cents) VALUES ('0151 496 0000', 99)"},
		{"change an order", "UPDATE orders SET cents = cents + 1 WHERE id = 2"},
	} {
		ctx, cancel := p.limit(patience)
		_, err := p.customers.Exec(ctx, step.sql)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			p.t.Fatalf("%s, a customer wanted to %s and still waited after %v", when, step.what, patience)
		}
		if err != nil {
			p.t.Fatalf("%s, a customer wanted to %s: %v", when, step.what, err)
		}
		if onlyRead {
			return
		}
	}
}

// finished checks what Migrate has to leave behind.
func (p *place) finished() {
	p.t.Helper()
	if got := p.do(p.customers, "SELECT data_type || ', nullable: ' || is_nullable FROM information_schema.columns WHERE table_name = 'orders' AND column_name = 'channel'"); got != "text, nullable: NO" {
		p.t.Fatalf("after Migrate the column channel is %q, want %q", got, "text, nullable: NO")
	}
	if _, err := p.customers.Exec(p.t.Context(), "INSERT INTO orders (phone, cents) VALUES ('1', 1)"); err != nil {
		p.t.Fatalf("after Migrate, an order that says nothing about its channel: %v", err)
	}
	if got := p.do(p.customers, "SELECT string_agg(DISTINCT channel, ' ') FROM orders"); got != "shop" {
		p.t.Errorf("after Migrate the orders have the channels %q, want shop for all", got)
	}
	switch got := p.do(p.customers, "SELECT pg_get_indexdef(indexrelid) || ' valid: ' || indisvalid FROM pg_index WHERE indexrelid = to_regclass('orders_digits')"); {
	case got == "":
		p.t.Errorf("after Migrate there is no index orders_digits")
	case !strings.Contains(got, "(digits(phone))"):
		p.t.Errorf("after Migrate the index orders_digits is %q, want one on digits(phone)", got)
	case !strings.HasSuffix(got, "valid: true"):
		p.t.Errorf("Migrate returned no error, and the index orders_digits is not valid, so no query uses it")
	}
	if n := p.pool.Stat().AcquiredConns(); n != 0 {
		p.t.Errorf("%d connection(s) still in use after Migrate", n)
	}
	for _, conn := range p.pool.AcquireAllIdle(p.t.Context()) {
		if got := p.do(conn, "SELECT current_setting('lock_timeout') || ' ' || current_setting('statement_timeout')"); got != "0 0" {
			p.t.Errorf("Migrate gave a connection back to the pool with lock_timeout and statement_timeout %s, want 0 0 as before", got)
		}
		conn.Release()
	}
}

func (p *place) wait(m *migration, after string) {
	p.t.Helper()
	select {
	case <-m.ready:
		if m.err != nil {
			p.t.Fatalf("%s, and Migrate returned %v", after, m.err)
		}
	case <-time.After(30 * time.Second):
		p.t.Fatalf("%s, and Migrate was not ready 30 seconds later", after)
	}
}

func TestMigrate(t *testing.T) {
	p := open(t, shop)
	const index = "SELECT indexrelid || ' in the file ' || pg_relation_filenode(indexrelid) FROM pg_index WHERE indexrelid = to_regclass('orders_digits')"
	first := ""
	for _, when := range []string{"a new shop", "everything is there already"} {
		ctx, cancel := p.limit(30 * time.Second)
		if err := Migrate(ctx, p.pool); err != nil {
			t.Fatalf("Migrate, %s: %v", when, err)
		}
		cancel()
		p.finished()
		if now := p.do(p.customers, index); first == "" {
			first = now
		} else if now != first {
			t.Errorf("everything was there already, and Migrate built the index again: it was %s and is %s", first, now)
		}
	}
}

func TestCustomersWhileTheIndexIsBuilt(t *testing.T) {
	p := open(t, shop)
	p.slowIndex()
	ctx, cancel := p.limit(50 * time.Second)
	defer cancel()
	m := p.start(ctx)
	if !p.until(m, buildsIndex) {
		p.finished()
		return
	}
	p.customer("while the index was built", false)
	p.quickIndex()
	p.wait(m, "the index could be built")
	p.finished()
}

// report reads the table in a transaction that stays open until end.
func (p *place) report() (end func()) {
	p.t.Helper()
	end, err := p.beginReport("0")
	if err != nil {
		p.t.Fatalf("the report: %v", err)
	}
	return end
}

// beginReport waits for a lock as long as lockTimeout says.
func (p *place) beginReport(lockTimeout string) (end func(), err error) {
	tx, err := p.customers.Begin(p.t.Context())
	if err != nil {
		return nil, err
	}
	end = sync.OnceFunc(func() { tx.Rollback(context.Background()) })
	_, err = tx.Exec(p.t.Context(), "SELECT set_config('lock_timeout', $1, true)", lockTimeout)
	if err == nil {
		_, err = tx.Exec(p.t.Context(), "SELECT sum(cents) FROM orders")
	}
	if err != nil {
		end()
		return nil, err
	}
	p.t.Cleanup(end)
	return end, nil
}

// queued returns how long Migrate waits for the table this time, by the clock of the server. It
// looks until the wait is over, so on a slow computer it sees less than there was, never more.
func (p *place) queued() (longest time.Duration) {
	for {
		var ms int64
		err := p.customers.QueryRow(p.t.Context(), `SELECT coalesce(max(extract(epoch FROM clock_timestamp() - waitstart) * 1000), 0)::bigint
			FROM pg_locks WHERE NOT granted AND relation = 'orders'::regclass AND mode = 'AccessExclusiveLock'`).Scan(&ms)
		now := time.Duration(ms) * time.Millisecond
		if err != nil || now == 0 || now < longest {
			return longest
		}
		longest = now
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCustomersDuringTheReport(t *testing.T) {
	p := open(t, shop)
	end := p.report()
	ctx, cancel := p.limit(50 * time.Second)
	defer cancel()
	m := p.start(ctx)
	var longest time.Duration
	for round := range int32(3) {
		// A Migrate that never waits is seen by its next try.
		if !p.untilOr(m, waits, func() bool { return p.tries.Load() > round+1 }) {
			t.Fatal("a report was still reading the orders, and Migrate said that it was ready. ALTER TABLE cannot have run")
		}
		queue := make(chan time.Duration, 1)
		go func() { queue <- p.queued() }()
		p.customer("while a report was reading and Migrate wanted to begin", true)
		longest = max(longest, <-queue)
	}
	if longest > longestQueue {
		t.Errorf("a report was reading, and Migrate stood in the queue for %v at a time, with every customer behind it, want about a second at most", longest)
	}
	end()
	p.wait(m, "the report was over")
	p.finished()
}

// Migrate is stopped while it builds the index. Then it runs again, and a report begins to read.
func TestStoppedAndRunAgain(t *testing.T) {
	p := open(t, shop)
	p.slowIndex()
	ctx, cancel := p.limit(30 * time.Second)
	defer cancel()
	m := p.start(ctx)
	if p.until(m, buildsIndex) {
		cancel()
		select {
		case <-m.ready:
			if !errors.Is(m.err, context.Canceled) {
				t.Errorf("ctx ended while the index was built, and Migrate returned %v, want an error wrapping context.Canceled", m.err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("ctx ended while the index was built, and Migrate had not returned 10 seconds later")
		}
	}
	// The server hears about the stop a moment later. Until then it would go on with the index.
	for i := 0; p.do(p.customers, "SELECT "+buildsIndex) == "true"; i++ {
		if i == 200 {
			p.do(p.customers, "SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity WHERE datname = current_database() AND application_name = 'migrate'")
		}
		time.Sleep(10 * time.Millisecond)
	}
	p.quickIndex()
	p.customer("after Migrate was stopped", false)

	// The report begins when Migrate has come to the index. If Migrate has locked the table at
	// that moment, the report tries again before the next statement on the index.
	begun := false
	reading := make(chan func(), 1)
	p.before = func(_ context.Context, sql string, _ []any) {
		if begun || !strings.Contains(strings.ToLower(sql), "orders_digits") {
			return
		}
		end, err := p.beginReport("200ms")
		if err == nil {
			begun = true
			reading <- end
		} else if !pgtest.Locked(err) {
			t.Errorf("the report: %v", err)
		}
	}
	ctx, cancel = p.limit(50 * time.Second)
	defer cancel()
	m = p.start(ctx)
	select {
	case end := <-reading:
		if p.until(m, waits) {
			p.customer("while a report was reading and Migrate ran again", true)
		}
		end()
		p.wait(m, "the report was over")
	case <-m.ready:
		if m.err != nil {
			t.Fatalf("Migrate was stopped while it built the index. The next run returned %v", m.err)
		}
	}
	p.finished()
}

func TestStoppedDuringTheReport(t *testing.T) {
	p := open(t, shop)
	p.report()
	ctx, cancel := p.limit(1500 * time.Millisecond)
	defer cancel()
	m := p.start(ctx)
	select {
	case <-m.ready:
		if !errors.Is(m.err, context.DeadlineExceeded) {
			t.Errorf("ctx ended while a report was reading, and Migrate returned %v, want an error wrapping context.DeadlineExceeded", m.err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("ctx ended while a report was reading, and Migrate was still trying 13 seconds later")
	}
}

func TestAnotherError(t *testing.T) {
	p := open(t, "CREATE TABLE something_else (id int)")
	ctx, cancel := p.limit(5 * time.Second)
	defer cancel()
	if err := Migrate(ctx, p.pool); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("there is no table orders, and Migrate returned %v, want the error of the database at once", err)
	}
}
