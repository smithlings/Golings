# Idioms: code that reads the way Go readers expect

Earlier chapters accept any code that passes. This one does not. Each
exercise ships code that compiles and mostly works, and the test fails it
on two things: a check that reads the source for a habit Go programmers
avoid, and an edge case the untidy version gets wrong. Rewriting the code the
way Go is usually written often fixes a bug you had not found yet.

The failure message names the problem, not the fix. Working out the fix is
the exercise.

Not every idiom is inside one file. In Go a type satisfies an interface
without naming it, so the package that uses a value declares the interface,
with only the methods it calls, and the package that implements it returns
a concrete type. 09_consumer_interface checks this across a small module
with two packages.

The mixed exercise, 10_mixed_invoice_total, is a small package of five
files. Most of it is already written the way Go is usually written. Read all
of it, decide which spots are worth changing, and leave the rest alone.

Idioms belong to one language. A habit that is right in Java or Python can
be a smell in Go, and the other way round. When you move to a new language,
find out what its own programmers expect before you write much of it:
read its style guide and some of its standard library.

## Finding out what Go expects

When you are not sure how Go code usually does something, search the standard
library, which ships as source with every Go install. Nothing needs the
network:

    cd "$(go env GOROOT)/src"
    grep -rn --include='*.go' '^func Parse' net/
    go doc -all net/netip

- Search for the shape of the code, such as `^func Parse` or `) String() string`,
  not for words in comments.
- Trust exported code in ordinary packages. Skip `internal`, `vendor`, `cmd`
  and `testdata`: they are not public API, and some predate current style.
- `go doc` shows what your own GOOS builds; grep sees every file.
- Three or four packages that agree are enough. One is a coincidence, and a
  pattern found only in old packages may be one Go has moved away from.

## Counting allocations

08_allocation_budget is about a function that runs for every request. Two
commands show what it costs the garbage collector:

    go test -run '^$' -bench . -benchmem ./pkg    # allocs/op, per call
    go build -gcflags=-m ./pkg                    # which values escape to the heap

Most code does not need this. Start from a profile that names the function,
and stop when the number is low enough.

Further reading: [Effective Go](https://go.dev/doc/effective_go) and
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
