# Key

## a
cost: 10 minutes
In the next two days most builds are green, and about one in eight is still red. Nobody
has learned why an hour cost 500 cents. The next real mistake of this kind gets three
tries as well.

## b
cost: 2 minutes
Ten times red, each time with the same line:

    price_test.go:12: Price(60) = 500, want 400

Then ten times each with a few numbers of your own. With 1, 2 and 3 it is always green,
and with 4 and 5 always red.

## c
cost: 2 minutes
    $ go test -run=TestPriceForAnHour -count=100 .
    ok      bikes   0.004s

Alone it is never red. So Price does not roll a dice of its own, and the rest of the
package has something to do with it.

## d
cost: half a day
The builds take three minutes less, and Ines gets a bill for it. About every second build
is red, as before.

## e
cost: 30 minutes
There are 40 tests in the package. Price adds a package variable to each price:

    var surcharge = 0 // cents, the city sets it on some days

And one of the 40 tests writes to it:

    func TestPriceOnSunday(t *testing.T) {
        surcharge = 100

Nothing sets it back.

## cause 1
verdict: wrong
A slow machine makes a test late, and then the log speaks of time. This test compares two
numbers, takes 0.00 seconds and gets exactly 100 too much. Which of the causes can change
a number?

## cause 2
verdict: wrong
The order of a map does change from run to run, and it does give tests that are sometimes
red. But -shuffle does not touch it, so the same seed would give both colours. And the
test alone would be red now and then. What does the seed fix?

## cause 3
verdict: right
TestPriceOnSunday sets the surcharge to 100 and leaves it there. When it runs before
TestPriceForAnHour, the hour costs 500. Of two tests in a random order, each is first
about half of the time, so every second build is red. In the order of the file the Sunday
comes later, and so the laptop was always green.

For today, t.Cleanup in the Sunday test sets the old value back, also when that test
fails. Better is a surcharge that Price gets as an argument, so that there is nothing to
set back. Leave -shuffle=on where it is. It has not broken anything, it has shown
something that was there for months.

## cause 4
verdict: wrong
Then the time of day would decide, and the same seed would give both colours. The test
alone would ask the server too, and it was green a hundred times. What do all the red runs
have in common?

## order
moves: b
cue: weak-test
The log has a number in it that makes a red run come back. A mistake that comes when you
want it is half solved, and it costs two minutes. Ten equal results also say that nothing
random is left once the order is fixed: not the machine, not a map, not the network. Only
the order is left, and that means the other tests. c says the same from the other side:
alone the test is never red. It costs two minutes more and is a good second move, but the
cause is certain without it.

Start the command ten times, as here. -count=10 is something else: it runs all tests ten
times in one process, and a variable that a test has changed stays changed until the end.
Then a green order turns red in the second round.

After that you know what to look for, and e is quick: which variable does Price read, and
which test writes to it? Without b it is half an hour of reading without a question.
Trying again is tempting because it works, for a while. A test that is red for a reason
you do not know is still telling you something.
