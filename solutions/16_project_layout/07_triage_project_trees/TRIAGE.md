# Triage: project trees

Eight Go projects, each with its files and what the people in it need. In a tree, a name with
a slash at the end is a directory, and what stands behind a file is what you would find
in it. For each project decide:

- **fine**: it does what the text above it asks for,
- **broken**: it does not. The build fails, or somebody does not get what the text promises,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. A layout that you would not have
chosen is not broken for that reason. Give yourself about a minute each and do not build
anything. Write the verdict, then why, then how sure you are, from 50% (a coin toss) to 100%.
The percent sign locks your answer, and the runner explains that case before you go on to the
next.

## 1. The bicycle workshop

A workshop keeps its repairs with this program. One person looks after it, 600 lines so far.
Everybody who needs it installs it with `go install example.org/bikes@latest`, and no other
program uses its code. A new colleague calls it a beginner's layout: no `cmd/`, no
`internal/`, no package at all besides `main`.

```text
go.mod           module example.org/bikes
bills.go         package main, 140 lines
customers.go     package main, 170 lines
customers_test.go
main.go          package main, 90 lines
repairs.go       package main, 200 lines
repairs_test.go
```

The top of `repairs.go`:

```go
type repair struct {
	owner customer
	cents int
}

func (r repair) paid(cents int) bool {
	return cents >= r.cents
}
```

Verdict: fine
Why: it does one job in 600 lines, and nobody can import package main
Sure: 85%

## 2. A big library for one task

The package `pricelist` reads the price lists of the suppliers, and needs a large library for
spreadsheets. To keep that out of the shop, `pricelist` got a `go.mod` of its own. The build
server changes into the top directory and runs `go test ./...`. The team relies on it: a
failing test anywhere in this repository must stop a change.

```text
go.mod                 module example.org/shop
main.go
orders/
  orders.go
  orders_test.go
pricelist/
  go.mod               module example.org/shop/pricelist
  pricelist.go
  pricelist_test.go
```

The only test in `pricelist_test.go`:

```go
func TestCents(t *testing.T) {
	if got := Cents(3); got != 300 {
		t.Errorf("Cents(3) = %d, want 300", got)
	}
}
```

Verdict: broken
Why: pricelist is another module now, so ./... at the top leaves its tests out
Sure: 70%

## 3. Numbers for monuments

Many programs import `example.org/roman` for its function `Format`. People without a Go
program of their own asked for a command, and it was added like this. Programs that import
the package must build as before, and the command must be installable.

```text
go.mod           module example.org/roman
roman.go         package roman
roman_test.go
cmd/
  roman/
    main.go      package main
```

```go
package main

import (
	"flag"
	"fmt"

	"example.org/roman"
)

func main() {
	n := flag.Int("n", 1, "the number to write in Roman numerals")
	flag.Parse()
	fmt.Println(roman.Format(*n))
}
```

Verdict: fine
Why: the package stays at the root, so its import path does not change
Sure: 85%

## 4. The receipt lists more

Until now, `Receipt` got the name and the number of items as two arguments. The mail is
going to show more of the order soon, so this change hands over the whole order. Nothing
else changes, and `Place` is in the file `orders/orders.go`. The program must still build.

```text
go.mod           module example.org/bakery
main.go
mail/
  mail.go
orders/
  orders.go
```

```go
package mail

import (
	"fmt"

	"example.org/bakery/orders"
)

func Receipt(o orders.Order) string {
	return fmt.Sprintf("To %s: %d items", o.Customer, len(o.Items))
}
```

```go
func Place(o Order) error {
	if len(o.Items) == 0 {
		return errors.New("an order without items")
	}
	outbox = append(outbox, mail.Receipt(o))
	return nil
}
```

Verdict: broken
Why: orders calls mail, and now mail imports orders: a circle
Sure: 75%

## 5. Labels from the same repository

The shop draws bar codes, and the program that prints the labels needs the same ones. Both
are in one repository and belong to one team. `labels` asks for `example.org/shop` in its
`go.mod`, and this is its `main.go`. Both programs must build.

```text
go.mod               module example.org/shop
main.go
internal/
  barcode/
    barcode.go
labels/
  go.mod             module example.org/labels
  main.go
```

```go
package main

import (
	"fmt"

	"example.org/shop/internal/barcode"
)

func main() {
	fmt.Println(barcode.Lines("4006381333931"))
}
```

Verdict: broken
Why: the path example.org/labels does not begin with example.org/shop
Sure: 65%

## 6. Stickers from another repository

Another program prints stickers for bicycles, with the bar codes of the shop. It is in a
repository of its own and asks for `example.org/shop` in its `go.mod`. This is its
`main.go`. Both programs must build.

```text
the repository shop
  go.mod             module example.org/shop
  main.go
  internal/
    barcode/
      barcode.go
the repository stickers
  go.mod             module example.org/shop/stickers
  main.go
```

```go
package main

import (
	"fmt"

	"example.org/shop/internal/barcode"
)

func main() {
	fmt.Println(barcode.Lines("90311017"))
}
```

Verdict: fine
Why: example.org/shop/stickers is below example.org/shop, where internal may be used
Sure: 60%

## 7. Helpers for the tests

Hundreds of programs import this library. The team promises that `Parse` and `Format` stay
as they are, and wants to be free to change everything else in any release, without a
warning and without breaking anybody.

```text
go.mod               module example.org/money
money.go             package money: Parse and Format
money_test.go
moneytest/
  moneytest.go       package moneytest
```

```go
// Package moneytest has helpers for our own tests.
package moneytest

import "math/rand/v2"

// Amounts returns n random amounts in cents.
func Amounts(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = rand.IntN(1_000_000)
	}
	return out
}
```

Verdict: broken
Why: every other module can import moneytest, whatever its comment says
Sure: 70%

## 8. Away with the models

Somebody has read that Go programs should not have a package `models`. The plan is to move
`Customer` to the package `customers` and `Order` to the package `orders`, and to delete
`models`. The code of the other files only changes where it names the two types. The program
must still build.

```text
go.mod           module example.org/garage
main.go
customers/
  customers.go
models/
  models.go
orders/
  orders.go
```

```go
package models

type Customer struct {
	ID   int
	Name string
}

type Order struct {
	Customer Customer
	Work     string
}
```

Verdict: depends
Why: whether customers uses Order, because orders will import customers
Sure: 70%

## Next time
Of every new package ask who imports it, and whether one of those is imported by it.
