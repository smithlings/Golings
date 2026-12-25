# First move: red every second time

A message from Ines, who works on the program of a bicycle hire:

> Since Monday about every second build is red, and nobody has touched the prices for
> months. It is always the same test. When I start it again, it is often green. On my
> laptop `go test ./...` has never been red. Two logs from the build server, from the same
> commit:
>
>     $ go test -shuffle=on ./...
>     -test.shuffle 1798013650672711379
>     --- FAIL: TestPriceForAnHour (0.00s)
>         price_test.go:12: Price(60) = 500, want 400
>     FAIL
>
>     $ go test -shuffle=on ./...
>     ok      bikes   0.006s
>
> On Monday the server got a new version of Go and a few new settings for the tests.
> The machine is old, and it has a lot to do in the morning. Can we let it try three times
> before it says red? What do I do first?

With `-shuffle=on`, go test runs the tests of a package in a random order. After a failure
it prints the number that this order was made from, and `-shuffle=` with that number gives
the same order again.

You can run any of these checks. They do not cost the same, and one check can decide what
the next one is worth.

Checks:

a. Let the server repeat a red build, three tries in total. (10 minutes)
b. Start `go test -shuffle=1798013650672711379 .` on your laptop ten times. (2 minutes)
c. Run TestPriceForAnHour alone, a hundred times. (2 minutes)
d. Rent a faster machine for the builds. (half a day)
e. Read Price and every test in its package. (30 minutes)

Causes:

1. The build server is too slow in the morning.
2. Price goes through a map, and the order is another one each time.
3. Another test changes something that this one uses.
4. Price asks a server of the city for the surcharge, and gets another answer now and then.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: red every time, if the order of the tests is the reason
Check: b

## Move 2

Expect:
Check:

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 3

## Next time
