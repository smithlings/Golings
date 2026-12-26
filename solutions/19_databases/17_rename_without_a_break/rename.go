// A shop sells flower bulbs. Its table products has a column price with the price in cents.
// Twice somebody read "price" and typed 12 for 12 euros. So the column gets the name
// price_cents.
//
// The shop is open day and night, and three servers run its program. A new version goes to
// one server after the other. For an hour, servers with the old version and servers with the new
// one work with the same table. If the new version is bad, they all go back to the one before.
//
// You write the plan for this, as a list of steps. A step changes the database, or it is the
// release of a new version of the program. A change happens as a whole or not at all, as in
// 19_databases/16_staged_migrations. SQL has these statements for columns:
//
//	ALTER TABLE products ADD COLUMN weight INTEGER NOT NULL DEFAULT 0
//	ALTER TABLE products RENAME COLUMN weight TO grams
//	ALTER TABLE products DROP COLUMN grams
//
// The plan below has two steps, and it works in a shop that closes at night. The tests carry
// out your plan. They use the program after each step, and during a release both versions of it.
//
// Done when: Plan returns a list of Step values, and with it
//
//   - every server can add a product, set a price and read a price at any time: after each
//     step, and during a release with the version before it and with the new one.
//   - each of them always reads the price that was set last, whichever server set it. The
//     prices from before the first step are kept too.
//   - at the end, products has a column price_cents and no column price.
//   - each Step has a Change or a Release, not both. A Release is a Program, and its Add, Set
//     and Get are one statement each. Between two, a server could stop.
package rename

// Program is one version of the shop's program, as the three statements that it sends.
// @name and @cents stand for values, as ? does.
type Program struct {
	Add string // adds a product with its price
	Set string // sets the price of a product
	Get string // reads the price of a product: one row with one number
}

// Step is one step of the plan.
type Step struct {
	Change  string   // SQL for the database, one or several statements
	Release *Program // or the new version, which goes to one server after the other
}

// first is the version that runs on all servers before the first step. The table is
//
//	CREATE TABLE products (
//		id    INTEGER PRIMARY KEY,
//		name  TEXT NOT NULL UNIQUE,
//		price INTEGER NOT NULL DEFAULT 0
//	);
var first = Program{
	Add: "INSERT INTO products (name, price) VALUES (@name, @cents)",
	Set: "UPDATE products SET price = @cents WHERE name = @name",
	Get: "SELECT price FROM products WHERE name = @name",
}

// Both write the two columns. They differ in the one that they read.
var (
	readsOld = Program{
		Add: "INSERT INTO products (name, price, price_cents) VALUES (@name, @cents, @cents)",
		Set: "UPDATE products SET price = @cents, price_cents = @cents WHERE name = @name",
		Get: first.Get,
	}
	readsNew = Program{
		Add: readsOld.Add,
		Set: readsOld.Set,
		Get: last.Get,
	}
)

// last knows nothing of the column price.
var last = Program{
	Add: "INSERT INTO products (name, price_cents) VALUES (@name, @cents)",
	Set: "UPDATE products SET price_cents = @cents WHERE name = @name",
	Get: "SELECT price_cents FROM products WHERE name = @name",
}

// Plan returns the steps from the column price to the column price_cents.
func Plan() []Step {
	return []Step{
		{Change: "ALTER TABLE products ADD COLUMN price_cents INTEGER NOT NULL DEFAULT 0"},
		// The first version still sets prices in the old column only, so that one is read.
		{Release: &readsOld},
		// From here on every server writes both, and no copy gets old again.
		{Change: "UPDATE products SET price_cents = price"},
		{Release: &readsNew},
		// Nobody reads the old column any more, so it may get old.
		{Release: &last},
		{Change: "ALTER TABLE products DROP COLUMN price"},
	}
}
