// Wrong: reads the larger of the two columns. When the first version lowers a price, the other column still has the old one.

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

var readsLarger = Program{
	Add: readsOld.Add,
	Set: readsOld.Set,
	Get: "SELECT max(price, price_cents) FROM products WHERE name = @name",
}

// last knows nothing of the column price.
var last = Program{
	Add: "INSERT INTO products (name, price_cents) VALUES (@name, @cents)",
	Set: "UPDATE products SET price_cents = @cents WHERE name = @name",
	Get: "SELECT price_cents FROM products WHERE name = @name",
}

func Plan() []Step {
	return []Step{
		{Change: "ALTER TABLE products ADD COLUMN price_cents INTEGER NOT NULL DEFAULT 0"},
		{Release: &readsLarger},
		{Change: "UPDATE products SET price_cents = price"},
		{Release: &last},
		{Change: "ALTER TABLE products DROP COLUMN price"},
	}
}
