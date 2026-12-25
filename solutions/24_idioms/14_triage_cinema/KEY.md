# Key

## 1
verdict: fine
cue: copied-value
Each method gets a copy of the Hall. The copy has the same map inside, so a seat that
SetSold stores is there for the original too. seats is copied as well, and nobody
changes it. GetFree counts right.

The reviewer has a point about the names: a Go reader expects h, Free and Sell. The
missing pointer is worth more than a remark on style, because it works by luck. As soon
as somebody replaces the map with a counter, sold++ lands on the copy and every seat
stays free. In real code such a type grows a field at a time, and the first number in it
is where the bug begins. A mutex as a field would be copied too.

## 2
verdict: broken
cue: shared-backing-array
Cutting out booking i moves all later ones a place to the left. The next one is now at
index i, and then i++ goes past it. Of a dozen cancelled bookings in a row, six stay in
the list.

A single cancelled booking is removed correctly, and so are two that do not stand side
by side. That is what a quick test tries. The reviewer dislikes the form of the loop,
and a new form alone does not help. slices.DeleteFunc does the whole job in one call.
If the loop ran from the end to the start, or did i-- after the cut, it would be right
as well. In real code the skipped neighbour turns up as "it works when I press the
button twice".

## 3
verdict: broken
cue: discarded-error
return err copies the value of err into the result, and the deferred function runs after
that. It stores the error of Close in a local variable that nobody reads any more. The
drive is full, and the office gets nil.

The code shows that somebody thought about Close, which is why it passes. If Close were
called before the return and its error returned, the office would hear of it. An error
from the write does arrive, since it is there before the return. In real code hardly any
test has a file that fails at Close, so this stays hidden until a drive is full.

## 4
verdict: fine
cue: untrusted-input
The text comes from a visitor, and the pattern decides what gets through: one letter
from A to T and a number from 1 to 99. Atoi cannot fail on one or two digits, so the
error that is thrown away is always nil.

MustCompile panics when the pattern is wrong. This pattern is a constant, so that would
happen at the start of the program on the developer's machine and never because of a
visitor. The answer would flip without the ^ and the $, since "xC12" would match and
text[1:] would be "C12". In Go, $ without the m flag matches only at the very end, not
before a final newline. In real code a short comment next to the _ saves the next reader
the same thought.

## 5
verdict: broken
cue: error-identity
%v writes the text of the error into a new one and drops the error itself. errors.Is
then finds nothing to compare with fs.ErrNotExist, the if never runs, and a new hall
gets an error where it should get the empty plan.

The reviewer is right that the text does not fit into a longer message. That would
only look odd in the log. With %w in the same clumsy sentence the program would work.
The message reads the same with both verbs, so nobody sees the difference in the log.
In real code a reviewer who has found one thing in a line tends to move on. Look at
such a line a second time, and ask who checks this error.

## 6
verdict: fine
cue: discarded-error
The documentation of strings.Builder says that its Write methods always return a nil
error. There is nothing to check, and the two underscores tell the reader that this
was a decision. The loop is old-fashioned, and it visits every film once.

Whether an ignored error matters depends on where the bytes go. If b were a file, a
network connection or a bufio.Writer, a full disk would go unnoticed and the answer
would flip. With range the loop is a line shorter, which is a good reason to change it
when you are there anyway. In real reviews remarks like these take up the most space,
and they hide the one that matters.

## 7
verdict: broken
cue: shared-backing-array
range takes the slice as it is before the first turn and counts through it.
slices.Delete moves the later reservations to the left in that same array. The one
behind a late one is now at index i, and the loop goes on with i+1, so it is never
looked at. Of two late ones in a row, one keeps its seats.

This is the modern way to write a loop and the modern way to delete, and together they
are wrong. Idiomatic code is easier to read, and that is all it promises.
slices.DeleteFunc with a function that returns r.Late is right. If at most one could
be late, nothing would go wrong. In real code this often appears when an old loop is
modernised.

## 8
verdict: broken
cue: bytes-not-characters
len and title[i] work with bytes. In "Amélie" the é is two bytes, and string turns each
of them into a character of its own. The sign says "A m Ã © l i e".

For titles in plain English the code is right, and those are the ones in the tests. The
reviewer talks about speed, which does not matter for a title of twenty letters. The old
loop is more than a matter of style here: for _, r := range title goes through the
characters and would be right. Titles that use combining accents need more than that. In
real programs you recognise this bug by the Ã in front of a strange sign.

## 9
verdict: fine
cue: discarded-error
The result has a name, so err in the deferred function is the result itself. If the
writes went well and Close fails, the function stores that error, and the caller gets
it. If a write failed, err is not nil and the first error stays.

Named results are a matter of taste for a short function without a defer. Here the name
does the work. With an unnamed result and a local variable err, the caller would get nil
when Close fails. Somebody who follows the reviewer's advice would create that bug. The
way back needs care too: a named result compiles only when a line such as var err error
goes. A comment such as "err is named for the defer" keeps the next tidy-up away.

## 10
verdict: broken
cue: number-edges
A float64 cannot hold 8.70 exactly. Times 100 it gives 869.9999999999999, and int cuts
off everything after the point. The bank gets 869 cents.

Many prices work: 8.50, 9.00 and 12.25 come out right, and those are the ones people
try. math.Round gives the nearest whole number, and using it before the conversion
gives the right cents for every price a cinema has. Best of all, the till sends cents
as a whole number from the start. If the price were only used to draw a chart, nobody
would care about one cent. In real code the missing cents show up at the end of the
month, when two sums that should be equal are not.

## 11
verdict: broken
cue: query-per-item
SortFunc calls the comparison again and again, and each call sends two requests. Forty
films need at least 39 comparisons, even if they arrive in the right order. That is 78
requests and more than one and a half seconds. In any other order it takes longer.

The reviewer talks about taste, and with two if statements the page would still be too
slow. You see no `for` loop here, and a function that is called over and over does not
look like one. Fetch each rating once, keep it next to its film, and sort after that.
Forty requests take 0.8 seconds, and a few of them at a time take less. In real code a
file is sometimes opened in a comparison in the same way.
