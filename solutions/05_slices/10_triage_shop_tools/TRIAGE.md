# Triage: the shop tools

Ten pieces of code from a small web shop. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Adding the free gift

Two customers start from the same basket, which was built with
`make([]string, 0, 10)` and holds two items. The shop calls `WithGift(basket,
"mug")` for one and `WithGift(basket, "pen")` for the other.

```go
func WithGift(basket []string, gift string) []string {
	return append(basket, gift)
}
```

Verdict: broken
Why: I append to a slice I was given, so both results share its spare capacity
Sure: 90%

## 2. Checks to run later

The functions are kept in a slice and called after the loop has ended.

```go
func PortChecks(ports []int) []func() string {
	var checks []func() string
	for _, port := range ports {
		checks = append(checks, func() string {
			return fmt.Sprintf("checking port %d", port)
		})
	}
	return checks
}
```

Verdict: fine
Why: each iteration has its own port since Go 1.22
Sure: 90%

## 3. A short title for the list view

Titles are typed by customers.

```go
func Shorten(title string) string {
	if len(title) <= 20 {
		return title
	}
	return title[:20] + "..."
}
```

Verdict: broken
Why: 20 bytes can end inside a character
Sure: 90%

## 4. One basket, two customers

Two customers start from the same basket, which was built with
`make([]string, 0, 10)` and holds two items. The shop calls `WithGift(basket,
"mug")` for one and `WithGift(basket, "pen")` for the other.

```go
func WithGift(basket []string, gift string) []string {
	return append(basket[:len(basket):len(basket)], gift)
}
```

Verdict: fine
Why: the capacity is cut to the length, so append must copy
Sure: 90%

## 5. How much is packed

The label shows this as a percentage while an order is being packed.

```go
func PercentPacked(packed, total int) int {
	if total == 0 {
		return 0
	}
	return packed / total * 100
}
```

Verdict: broken
Why: 3 / 4 is 0 in integers, before the multiplication
Sure: 90%

## 6. Tags of a product

`strings.Fields` splits a text at its spaces. Callers only range over the result and
print its length.

```go
func TagsOf(line string) []string {
	var tags []string
	for _, word := range strings.Fields(line) {
		if strings.HasPrefix(word, "#") {
			tags = append(tags, word[1:])
		}
	}
	return tags
}
```

Verdict: fine
Why: append, range and len all accept a nil slice
Sure: 90%

## 7. The price in the middle

Used on the statistics page. There is always at least one price, and with an
even number of prices the higher of the middle two is wanted.

```go
func Median(prices []int) int {
	slices.Sort(prices)
	return prices[len(prices)/2]
}
```

Verdict: depends
Why: it sorts the slice of the caller, who may still need the order
Sure: 90%

## 8. Reading the nightly exports

It runs every night over about 50,000 small files. The process may have 1,024
files open at once.

```go
func TotalSize(paths []string) (int64, error) {
	var total int64
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return 0, err
		}
		total += info.Size()
	}
	return total, nil
}
```

Verdict: broken
Why: no file is closed until the whole function returns
Sure: 90%

## 9. The spring sale

The caller expects its own prices to change.

```go
func Discount(prices []int, percent int) {
	for i := range prices {
		prices[i] -= prices[i] * percent / 100
	}
}
```

Verdict: fine
Why: it writes through the index, into the array of the caller
Sure: 90%

## 10. How many would you like?

The text comes from a form field, and the result is saved in the
order without another check.

```go
func Quantity(field string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(field))
	return n
}
```

Verdict: broken
Why: a bad number becomes a quantity of 0 without a word
Sure: 90%

## Next time
