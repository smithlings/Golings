// Package pgtest gives each test of the pack tables of its own, in the server that
// setup made. It never connects to any other server.
package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// notRun starts the line that tells the runner that no test has run.
const notRun = "golings: not run: "

const setup = "go run ./cmd/golings setup postgres"

// Making a database writes 15 MB to the disk, so there is one for each test
// process, which is kept for the next run. Each test has a schema in it, which is
// a namespace for tables.
const (
	database = "exercise_%d"
	schema   = "test_"
	maxSize  = 30 << 20 // bytes
)

// server has two connections for the whole run of the tests. The first holds the
// lock on the name of the database, and the second works in it.
var server struct {
	sync.Mutex
	locked, conn *pgx.Conn
	name         string
}

// Main runs the tests of an exercise when the server answers. Otherwise it says
// so once and ends, because failing tests would look like a wrong answer.
func Main(m *testing.M) {
	if err := Connect(context.Background()); err != nil {
		fmt.Printf("%s%v\nThis says nothing about your code: no test has run.\n", notRun, err)
		os.Exit(1)
	}
	code := m.Run()
	disconnect()
	os.Exit(code)
}

// Connect logs in to our server and takes a database that no other test process uses.
func Connect(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// The driver reads these too, and they point to a database of the learner.
	for _, v := range os.Environ() {
		if name, _, _ := strings.Cut(v, "="); strings.HasPrefix(name, "PG") {
			os.Unsetenv(name)
		}
	}
	address, folder, err := find("postgres")
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, address)
	if err != nil {
		return fmt.Errorf("the Postgres server of this pack, which does not answer. Start it with: %s\n(%w)", setup, err)
	}
	if folder != "" {
		var used string
		if err := conn.QueryRow(ctx, "SHOW data_directory").Scan(&used); err != nil {
			return err
		}
		if !sees(ctx, conn, folder) {
			conn.Close(ctx)
			return fmt.Errorf("the Postgres server of this pack, which is not running. The one that answers uses another folder, %s. Start it with: %s", used, setup)
		}
	}
	server.locked = conn
	if err := takeDatabase(ctx); err != nil {
		disconnect()
		return err
	}
	return nil
}

func disconnect() {
	for _, c := range []*pgx.Conn{server.conn, server.locked} {
		if c != nil {
			c.Close(context.Background())
		}
	}
}

// sees reports whether the server runs on folder. The path that it names proves
// nothing, because a folder can be renamed and copied. The runner asks in the same way.
func sees(ctx context.Context, conn *pgx.Conn, folder string) (there bool) {
	name := "golings-" + strings.ToLower(rand.Text())
	file := filepath.Join(folder, name)
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		return false
	}
	defer os.Remove(file)
	err := conn.QueryRow(ctx, "SELECT (pg_stat_file($1, true)).size IS NOT NULL", name).Scan(&there)
	return err == nil && there
}

// address returns the URL of a database in our server.
func address(name string) (string, error) {
	to, _, err := find(name)
	return to, err
}

// find returns the URL of a database in our server and the folder on which that
// server has to run. The folder is "" for a container.
func find(name string) (to, folder string, err error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	for {
		made := filepath.Join(dir, ".golings", "extras", "postgres", "server")
		data, err := os.ReadFile(filepath.Join(made, "server.json"))
		if err == nil {
			var s struct {
				Port                int
				Way, User, Password string
			}
			if err := json.Unmarshal(data, &s); err != nil {
				return "", "", fmt.Errorf("the Postgres server of this pack, and server.json cannot be read: %w", err)
			}
			u := url.URL{Scheme: "postgres", User: url.UserPassword(s.User, s.Password), Host: fmt.Sprintf("127.0.0.1:%d", s.Port), Path: name, RawQuery: "sslmode=disable"}
			if s.Way == "programs" {
				folder = filepath.Join(made, "data")
			}
			return u.String(), folder, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", fmt.Errorf("the Postgres server of this pack, which is not set up. Set it up with: %s", setup)
		}
		dir = parent
	}
}

// takeDatabase finds the first database whose lock is free, and makes it if it is
// not there yet. The lock goes when this process ends, however it ends, so a
// schema in a free database is one that a killed test has left.
func takeDatabase(ctx context.Context) error {
	for n, free := 1, false; !free; n++ {
		server.name = fmt.Sprintf(database, n)
		if err := server.locked.QueryRow(ctx, "SELECT pg_try_advisory_lock(hashtext($1))", server.name).Scan(&free); err != nil {
			return err
		}
	}
	var size int64 // -1 when there is no such database
	if err := server.locked.QueryRow(ctx, "SELECT coalesce((SELECT pg_database_size(oid) FROM pg_database WHERE datname = $1), -1)", server.name).Scan(&size); err != nil {
		return err
	}
	// It starts with 8 MB. Nothing cleans it up, because autovacuum is off.
	if size > maxSize {
		if _, err := server.locked.Exec(ctx, "DROP DATABASE "+server.name+" WITH (FORCE)"); err != nil {
			return err
		}
		size = -1
	}
	if size < 0 {
		if _, err := server.locked.Exec(ctx, "CREATE DATABASE "+server.name); err != nil {
			return err
		}
	}
	to, err := address(server.name)
	if err != nil {
		return err
	}
	if server.conn, err = pgx.Connect(ctx, to); err != nil {
		return err
	}
	rows, _ := server.conn.Query(ctx, "SELECT nspname FROM pg_namespace WHERE starts_with(nspname, $1)", schema)
	old, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, name := range old {
		if err := drop(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

// drop ends what a test has left running in the database, waits until it is gone,
// and removes the schema of that test.
func drop(ctx context.Context, name string) error {
	for {
		var left int
		err := server.conn.QueryRow(ctx, `SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity
			WHERE datname = current_database() AND pid <> pg_backend_pid() AND backend_type = 'client backend'`).Scan(&left)
		if err != nil {
			return err
		}
		if left == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	_, err := server.conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+name+" CASCADE")
	return err
}

// create makes a schema and returns the address that leads to it.
func create(ctx context.Context) (name, to string, err error) {
	name = schema + strings.ToLower(rand.Text())
	if _, err := server.conn.Exec(ctx, "CREATE SCHEMA "+name); err != nil {
		return "", "", err
	}
	to, err = address(server.name)
	return name, to + "&search_path=" + name, err
}

// New makes an empty place for the tables of one test, runs statements in it and
// returns its URL. It is gone when the test ends.
func New(t testing.TB, statements string) string {
	t.Helper()
	server.Lock()
	defer server.Unlock()
	name, to, err := create(t.Context())
	if err != nil {
		t.Fatalf("make a schema for this test: %v", err)
	}
	t.Cleanup(func() {
		server.Lock()
		defer server.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := drop(ctx, name); err != nil {
			t.Errorf("remove the tables of this test: %v", err)
		}
	})
	Run(t, to, statements)
	return to
}

// Run executes statements at url, on a connection of its own.
func Run(t testing.TB, url, statements string) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if _, err := conn.PgConn().Exec(t.Context(), statements).ReadAll(); err != nil {
		t.Fatal(err)
	}
}

// RunUnlessLocked is Run for a Tracer. A learner's transaction may hold a lock that the
// statement needs, and it goes on only when the Tracer returns. So the statement gives up
// after a moment. A slow computer changes nothing, because only waiting for a lock counts.
func RunUnlessLocked(ctx context.Context, url, statement string) (locked bool, err error) {
	conn, err := pgx.Connect(ctx, url+"&lock_timeout=200ms")
	if err != nil {
		return false, err
	}
	defer conn.Close(context.Background())
	_, err = conn.Exec(ctx, statement)
	if Locked(err) {
		return true, nil
	}
	return false, err
}

// Locked reports whether a statement gave up because of its lock_timeout.
func Locked(err error) bool {
	refusal, ok := errors.AsType[*pgconn.PgError](err)
	return ok && refusal.Code == "55P03"
}

// Pool opens a pool to url. change may set options first.
func Pool(t testing.TB, url string, change func(c *pgxpool.Config)) *pgxpool.Pool {
	t.Helper()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 4 // on every computer, not one per processor
	if change != nil {
		change(config)
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	// Close waits for connections that are still in use. A test that forgets one
	// must not hang here.
	t.Cleanup(func() {
		closed := make(chan struct{})
		go func() { pool.Close(); close(closed) }()
		select {
		case <-closed:
		case <-time.After(5 * time.Second):
			t.Errorf("%d connection(s) of the pool were never given back", pool.Stat().AcquiredConns())
		}
	})
	return pool
}

// Before is called with each statement before it goes to the server. Set it as
// the Tracer of a connection. pgx sends BEGIN and COMMIT as statements too.
type Before func(ctx context.Context, sql string, args []any)

func (b Before) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	b(ctx, q.SQL, q.Args)
	return ctx
}

// TraceBatchStart reports the statements of a batch, which pgx sends together.
func (b Before) TraceBatchStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceBatchStartData) context.Context {
	for _, q := range d.Batch.QueuedQueries {
		b(ctx, q.SQL, q.Arguments)
	}
	return ctx
}

func (b Before) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

func (b Before) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}

func (b Before) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Try checks what the exercises need: two connections that see the same table.
// One writes, and the other sees the row only after the commit.
func Try(ctx context.Context) (result string, err error) {
	if err := Connect(ctx); err != nil {
		return "", err
	}
	defer disconnect()
	name, to, err := create(ctx)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, drop(context.Background(), name)) }()
	var conns [2]*pgx.Conn
	for i := range conns {
		if conns[i], err = pgx.Connect(ctx, to); err != nil {
			return "", err
		}
		defer conns[i].Close(context.Background())
	}
	rows := func() (n int, err error) {
		err = conns[1].QueryRow(ctx, "SELECT count(*) FROM tries").Scan(&n)
		return n, err
	}
	if _, err := conns[0].Exec(ctx, "CREATE TABLE tries (id int)"); err != nil {
		return "", err
	}
	tx, err := conns[0].Begin(ctx)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO tries VALUES (1)"); err != nil {
		return "", err
	}
	before, err1 := rows()
	err2 := tx.Commit(ctx)
	after, err3 := rows()
	if err := errors.Join(err1, err2, err3); err != nil {
		return "", err
	}
	if before != 0 || after != 1 {
		return "", fmt.Errorf("the second connection saw %d rows before the commit and %d after it, want 0 and 1", before, after)
	}
	var version string
	if err := conns[0].QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil {
		return "", err
	}
	return "Postgres " + version + " works, with two connections at the same time.", nil
}
