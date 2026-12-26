package rename

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// shopFirst is a copy of first, so that a change there does not change the test.
var shopFirst = Program{
	Add: "INSERT INTO products (name, price) VALUES (@name, @cents)",
	Set: "UPDATE products SET price = @cents WHERE name = @name",
	Get: "SELECT price FROM products WHERE name = @name",
}

func TestEachStepIsOneThing(t *testing.T) {
	steps := Plan()
	if len(steps) == 0 {
		t.Fatal("Plan has no steps")
	}
	for i, s := range steps {
		if (s.Change == "") == (s.Release == nil) {
			t.Errorf("step %d has a Change: %v, and a Release: %v, want one of the two", i+1, s.Change != "", s.Release != nil)
		}
		if s.Release == nil {
			continue
		}
		for _, sent := range []string{s.Release.Add, s.Release.Set, s.Release.Get} {
			if sent = strings.TrimSpace(sent); sent == "" {
				t.Errorf("the program of step %d has an empty statement, want Add, Set and Get", i+1)
			} else if strings.Contains(strings.TrimRight(sent, "; \n\t"), ";") {
				t.Errorf("the program of step %d sends two statements at once, and a server can stop between them, want one:\n%s", i+1, sent)
			}
		}
	}
}

func TestShopStaysOpen(t *testing.T) {
	s := openBulbShop(t)
	running := shopServer{"the first version", shopFirst}
	s.isOpen("before the first step", running)
	for i, step := range Plan() {
		if step.Release == nil {
			when := fmt.Sprintf("after step %d, a change of the database", i+1)
			s.change(i+1, step.Change)
			s.isOpen(when, running)
			continue
		}
		next := shopServer{fmt.Sprintf("the version of step %d", i+1), *step.Release}
		s.isOpen(fmt.Sprintf("during step %d, a release", i+1), running, next)
		running = next
		s.isOpen(fmt.Sprintf("after step %d, a release", i+1), running)
	}
}

func TestColumnsAtTheEnd(t *testing.T) {
	s := openBulbShop(t)
	for i, step := range Plan() {
		s.change(i+1, step.Change)
	}
	rows, err := s.db.QueryContext(t.Context(), "SELECT name FROM pragma_table_info('products')")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(columns, "price") || !slices.Contains(columns, "price_cents") {
		t.Errorf("after the last step, products has the columns %v, want price_cents among them and no price", columns)
	}
}

// shopServer is a server of the shop, with the version that it runs.
type shopServer struct {
	version string
	Program
}

// shopPrice is what a product costs, and who said so.
type shopPrice struct {
	cents int
	from  string
}

// bulbShop is the database, and what every server should read from it.
type bulbShop struct {
	t      *testing.T
	db     *sql.DB
	names  []string
	prices map[string]shopPrice
	old    int // so many products from the beginning have a new price by now
	cents  int // about the last price that was set
}

const oldProducts = 60 // enough for the first 12 releases of a plan

func openBulbShop(t *testing.T) *bulbShop {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // every :memory: connection is a separate database
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(t.Context(), `CREATE TABLE products (
		id    INTEGER PRIMARY KEY,
		name  TEXT NOT NULL UNIQUE,
		price INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		t.Fatal(err)
	}
	s := &bulbShop{t: t, db: db, prices: map[string]shopPrice{}, cents: 1000}
	for i := range oldProducts {
		name, cents := fmt.Sprintf("tulip %d", i), 100+i
		if i == oldProducts-1 {
			name, cents = "catalogue", 0
		}
		if _, err := db.ExecContext(t.Context(), shopFirst.Add, sql.Named("name", name), sql.Named("cents", cents)); err != nil {
			t.Fatal(err)
		}
		s.names = append(s.names, name)
		s.prices[name] = shopPrice{cents, "it had this price before the first step"}
	}
	return s
}

// change runs the SQL of a step, as a whole or not at all.
func (s *bulbShop) change(number int, change string) {
	s.t.Helper()
	tx, err := s.db.BeginTx(s.t.Context(), nil)
	if err != nil {
		s.t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(s.t.Context(), change); err != nil {
		s.t.Fatalf("step %d cannot change the database: %v", number, err)
	}
	if err := tx.Commit(); err != nil {
		s.t.Fatal(err)
	}
}

// isOpen lets every server add products and set prices, and every server read them.
func (s *bulbShop) isOpen(when string, servers ...shopServer) {
	s.t.Helper()
	s.read(when, servers, s.names...)
	for _, a := range servers {
		name := fmt.Sprintf("crocus %d", len(s.names))
		s.names = append(s.names, name)
		s.cents += 10
		s.set(when, a, "add a product", a.Add, name, s.cents)
		s.read(when, servers, name)
		for _, b := range servers { // somebody else sets the price of the new product
			s.set(when, b, "set a price", b.Set, name, s.cents-3)
			s.read(when, servers, name)
		}
		for _, b := range servers { // two servers set the price of an old one
			name := s.names[s.old]
			s.old++
			for _, change := range []int{3, -3} { // the second one makes it dearer, then cheaper
				s.cents += 10
				s.set(when, a, "set a price", a.Set, name, s.cents)
				s.read(when, servers, name)
				s.set(when, b, "set a price", b.Set, name, s.cents+change)
				s.read(when, servers, name)
			}
		}
	}
	s.read(when, servers, s.names...)
}

func (s *bulbShop) set(when string, by shopServer, what, statement, name string, cents int) {
	s.t.Helper()
	_, err := s.db.ExecContext(s.t.Context(), statement, sql.Named("name", name), sql.Named("cents", cents))
	if err != nil {
		s.t.Fatalf("%s, a server with %s cannot %s: %v", when, by.version, what, err)
	}
	s.prices[name] = shopPrice{cents, fmt.Sprintf("a server with %s set it %s", by.version, when)}
}

func (s *bulbShop) read(when string, servers []shopServer, names ...string) {
	s.t.Helper()
	for _, by := range servers {
		get, err := s.db.PrepareContext(s.t.Context(), by.Get)
		if err != nil {
			s.t.Fatalf("%s, a server with %s cannot read a price: %v", when, by.version, err)
		}
		for _, name := range names {
			var cents sql.Null[int]
			err := get.QueryRowContext(s.t.Context(), sql.Named("name", name)).Scan(&cents)
			want := s.prices[name]
			switch {
			case errors.Is(err, sql.ErrNoRows):
				s.t.Fatalf("%s, a server with %s does not find the product %q", when, by.version, name)
			case err != nil:
				s.t.Fatalf("%s, a server with %s cannot read a price: %v", when, by.version, err)
			case !cents.Valid:
				s.t.Fatalf("%s, a server with %s reads NULL as the price of %q, want %d: %s", when, by.version, name, want.cents, want.from)
			case cents.V != want.cents:
				s.t.Fatalf("%s, a server with %s reads the price %d for %q, want %d: %s", when, by.version, cents.V, name, want.cents, want.from)
			}
		}
		get.Close()
	}
}
