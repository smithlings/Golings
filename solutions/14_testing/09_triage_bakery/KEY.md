# Key

## 1
verdict: broken
cue: shared-backing-array
before := orders copies the slice header, and both headers point at the same array.
If Sorted sorts in place, before changes together with orders. The test compares a
list with itself and can never fail.

The variable is called before, and that name is what gets it through a review. Ask
what was really copied. With before := slices.Clone(orders) the test would work, and
so would a want list written out by hand. An array or a string would be safe with a
plain assignment. In real code this turns up wherever a test keeps "the old value"
of a slice, a map or a pointer.

## 2
verdict: fine
cue: weak-test
A test that panics is a failed test, so the two calls are enough. If the division by
zero comes back, the run stops with a stack trace that points at the line.

A test without a single if looks unfinished. Often it is: if the bug had been a
wrong average, this would catch nothing. Here the name says exactly what is
checked, and the bug was the panic. Checking for 0 as well would cost one line and
make it a better test, but the question was this one bug. In real code you meet the
same shape as a smoke test, which only shows that something starts.

## 3
verdict: fine
cue: map-order
Sorting puts equal names next to each other and removes none. With the bug, got is
gluten, milk, milk, and that is not equal to want.

Changing the result before comparing it looks like cheating. It is right here
because the order is not promised, and a function that collects names in a map gives
another order on each run. Without the sort this test would go red now and then
although nothing is wrong. The answer would flip if the test also called
slices.Compact, which removes neighbours that are equal, or if the label had to
follow the order of the recipe.

## 4
verdict: broken
cue: discarded-error
With the bug, ParsePrice returned 0 and nil. The test drops the error and checks that
the price is 0, which is just what the broken code gives.

The underscore is the cue. The message even says "want it rejected", but rejecting
happens in the second result and nobody looks at it. if err == nil would do the job.
The check for 0 is worth something against a different bug, one that reads "4,20" as
420. In real code such a test often starts out right and loses its error check when
somebody tidies up. When a function can fail, look first at what the test does with
the error.

## 5
verdict: broken
cue: weak-test
The test repeats the formula and takes the rate from the same place as the code. If
the rate is 70 again, got and want are both ten times too high and still agree.

Work out one case by hand and write the number down: the tax on 400 cents is 28.
That number comes from the tax office and not from the program. This test would
catch a mistake inside Tax, such as dividing by 10, so it is not worthless. It is
blind to the bug it was written for. In real code the shared part is often larger: a
helper, a template, or a file of expected results that was made by running the
program.

## 6
verdict: fine
cue: weak-test
Inside synctest.Test the clock is fake. Both sleeps return immediately, and time.Now has
moved by exactly the time that was asked for. With the bug, the first check sees 200
where it wants 400.

A sleep in a test is normally a warning: too short and the test is flaky, too long
and everybody waits. Here it is neither, and checking one second before the limit is
as safe as checking an hour before. The answer would flip without the bubble,
because nobody runs a test for four hours. It would also flip if the time came from
outside the bubble, for example from a database server.

## 7
verdict: broken
cue: weak-test
Both lines lack the "x", so ParseOrder refuses them for their shape and never gets to
the number. The test is green with the bug and without it.

Any error satisfies err == nil, also one for the wrong reason. A bad input should be
wrong in one way only: "0 x rye" would do. It helps to keep a good line next to it,
such as "1 x rye", that differs in nothing else. The lines may well have been right
once, before the format got its "x". In real code this happens when a format
changes and the tests for errors stay green, so nobody opens them.

## 8
verdict: depends
cue: weak-test
The fact that flips it is whether LABEL_PRINTER is set on the build server. If it is,
the test prints a name of 30 letters and goes red when it is cut. If it is not, the
test is skipped on every run, and go test reports the package as ok.

Skipping is polite to people who have no printer at hand. The price is that a test
which never runs looks just like one that passes, unless you use -v. The question to
ask is where it does run. Many teams let the build fail when the variable is
missing there. In real projects the variable often gets lost when the build moves to
a new server.

## 9
verdict: broken
cue: weak-test
The assertions sit inside a loop over the result. When Leftovers returns nothing, the
loop has nothing to do and the test ends green. This is the one bug it was meant to
find.

If the list came back with a wrong bread, the test would notice, and with too many it
would panic at want[i]. It misses only lists that are too short. slices.Equal(got,
want) compares the length as well. Whenever an assertion stands inside a loop or an
if, ask what happens when that body never runs. In real code the loop often goes over
rows from a database that nobody has filled.

## 10
verdict: fine
cue: error-identity
Comparing the text of an error is usually a bad sign, because a small change of words
breaks the check. Here the text is what the office reads, and the line number in it is
what was missing. With the bug the message is "bad price", and the test goes red.

It asks for "line 2" only and leaves the other words free. The bad line is in the
middle, so code that always says line 1 fails too. If callers had to react to the
error in code, a type with a Line field and errors.As would be the better promise. A
test that compares the whole message would also catch the bug, and break more often.
