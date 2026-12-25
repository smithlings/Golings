# Triage: the bakery

Ten tests from the program of a bakery with several shops. Each was written after
a bug, to keep that bug from coming back. The text above a test says what the code
should do and what the bug was. The bug is fixed now. For each test decide:

- **fine**: it goes red if the bug comes back, and stays green until then,
- **broken**: the bug can come back and the test stays green,
- **depends**: a fact that is not given here decides it. Name that fact.

Judge only the bug in the text, not what else could be tested. Some of these are
fine, and some of the fine ones look wrong. Give yourself about a minute each and
do not run the code. Write the verdict, then why, then how sure you are, from 50%
(a coin toss) to 100%. The percent sign locks your answer, and the runner explains
that case before you go on to the next.

## 1. The list that changed its order

`Sorted` returns the orders in alphabetical order and leaves the caller's slice as
it is. The bug: it sorted the caller's slice too, and the shop lost track of who
had ordered first.

```go
func TestSortedLeavesTheOrdersAlone(t *testing.T) {
	orders := []string{"rye", "bun", "baguette"}
	before := orders
	Sorted(orders)
	if !slices.Equal(orders, before) {
		t.Errorf("orders = %v, want them still %v", orders, before)
	}
}
```

Verdict: broken
Why: before is the same slice as orders, so the two are always equal
Sure: 90%

## 2. The first day of a new shop

`Average` takes the loaves sold on each day and returns the average. The bug: a new
shop has no days yet, and `Average` panicked with a division by zero.

```go
func TestAverageOfANewShopDoesNotPanic(t *testing.T) {
	Average(nil)
	Average([]int{})
}
```

Verdict: fine
Why: a panic fails a test, with or without an assertion
Sure: 90%

## 3. What is in this bread?

`Allergens` returns every allergen in a recipe once. The order is not promised. The
bug: when two ingredients contained milk, the label said "milk, milk".

```go
func TestAllergensNamesEachOnce(t *testing.T) {
	recipe := []Ingredient{
		{Name: "butter", Allergens: []string{"milk"}},
		{Name: "flour", Allergens: []string{"gluten"}},
		{Name: "cream", Allergens: []string{"milk"}},
	}
	got := Allergens(recipe)
	slices.Sort(got)
	if want := []string{"gluten", "milk"}; !slices.Equal(got, want) {
		t.Errorf("Allergens = %v, want %v", got, want)
	}
}
```

Verdict: fine
Why: sorting hides only the order, and a second milk still shows
Sure: 90%

## 4. Bread for nothing

`ParsePrice` turns text such as "4.20" into cents, and returns 0 and an error for
anything else. The bug: for a price with a typo it returned 0 and no error, and the
till sold the bread for nothing.

```go
func TestParsePriceRejectsTypos(t *testing.T) {
	for _, text := range []string{"4.2x", "four", "4,20", ""} {
		price, _ := ParsePrice(text)
		if price != 0 {
			t.Errorf("ParsePrice(%q) = %d, want it rejected", text, price)
		}
	}
}
```

Verdict: broken
Why: the price was 0 with the bug as well, and the error is thrown away
Sure: 90%

## 5. Ten times the tax

The tax on bread is 7%. The code keeps the rate in `breadTaxPercent`, and `Tax` works
with it. The bug: somebody had typed 70 there.

```go
func TestTaxOnBread(t *testing.T) {
	for _, cents := range []int{100, 400, 1200} {
		want := cents * breadTaxPercent / 100
		if got := Tax(cents); got != want {
			t.Errorf("Tax(%d) = %d, want %d", cents, got, want)
		}
	}
}
```

Verdict: broken
Why: want is made from the same wrong rate as got
Sure: 90%

## 6. Half price in the afternoon

A loaf costs half as much from four hours after it was baked. `Bake` notes the time
with `time.Now`, and `Price` looks at the clock again. The bug: the code counted
minutes in place of hours, so bread was half price after four minutes.

```go
func TestHalfPriceAfterFourHours(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		loaf := Bake("rye", 400)
		time.Sleep(4*time.Hour - time.Second)
		if got := loaf.Price(); got != 400 {
			t.Errorf("just before four hours: %d, want 400", got)
		}
		time.Sleep(time.Second)
		if got := loaf.Price(); got != 200 {
			t.Errorf("after four hours: %d, want 200", got)
		}
	})
}
```

Verdict: fine
Why: the clock in the bubble is fake, so the sleeps are exact and take no time
Sure: 90%

## 7. An order for no loaves

An order line is a number, an "x" and a bread, such as "3 x rye". `ParseOrder`
returns an error for a line that does not look like this, and for a number below 1.
The bug: it accepted 0, and the driver went out with an empty box.

```go
func TestParseOrderRejectsZero(t *testing.T) {
	for _, line := range []string{"0 rye", "0 baguette"} {
		if _, err := ParseOrder(line); err == nil {
			t.Errorf("ParseOrder(%q) gave no error", line)
		}
	}
}
```

Verdict: broken
Why: the lines have no x, so they are refused before the number is checked
Sure: 90%

## 8. Names on the labels

`PrintLabel` sends a name to a label printer and returns the text the printer says
it has printed. The bug: names of more than 20 letters were cut. The build server
runs all tests before each release. The developers have no label printer.
`os.Getenv` reads a setting from the environment, and returns "" if it is not set.

```go
func TestLongNamesAreNotCut(t *testing.T) {
	address := os.Getenv("LABEL_PRINTER")
	if address == "" {
		t.Skip("LABEL_PRINTER is not set")
	}
	const name = "Sunflower and pumpkin seed rye"
	printed, err := PrintLabel(address, name)
	if err != nil {
		t.Fatal(err)
	}
	if printed != name {
		t.Errorf("printed %q, want %q", printed, name)
	}
}
```

Verdict: depends
Why: is LABEL_PRINTER set on the build server? If not, the test is skipped
Sure: 90%

## 9. Monday's leftovers

`Leftovers` returns the breads that go to the food bank on a day. The bug: on Mondays
the list came back empty.

```go
func TestLeftoversOnMonday(t *testing.T) {
	want := []string{"bun", "rye"}
	for i, got := range Leftovers("Monday") {
		if got != want[i] {
			t.Errorf("bread %d = %q, want %q", i, got, want[i])
		}
	}
}
```

Verdict: broken
Why: with an empty list the loop body never runs
Sure: 90%

## 10. Which line is wrong?

The office pastes a price list with hundreds of lines. When one is wrong, the error
has to say which. The bug: it said only "bad price".

```go
func TestLoadPricesNamesTheLine(t *testing.T) {
	_, err := LoadPrices("rye 420\nbun eighty\nbaguette 190\n")
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("LoadPrices = %v, want an error that names line 2", err)
	}
}
```

Verdict: fine
Why: the text of the error is the promise here, so the test has to read it
Sure: 90%

## Next time
