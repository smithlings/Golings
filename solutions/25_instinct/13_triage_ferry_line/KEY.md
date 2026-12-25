# Key

## 1
verdict: broken
cue: number-edges
A uint cannot be negative. With 100 seats and 103 bookings, Seats-Booked is not -3 but
a number with twenty digits, and that is more than enough for everybody. The fullest
ferry of the summer is the one that keeps selling.

The unsigned type looks careful, since there is no such thing as -3 seats. The
difference of two counts can still be below zero. Compare without subtracting:
c.Booked+people <= c.Seats. With int fields the code would be right as it is, and also
if the office never went over the limit. In real code the subtraction is often in a
method called Free, and the page then offers 18446744073709551613 seats.

## 2
verdict: fine
cue: defer-in-loop
The defer is inside a function that is written and called in the same turn of the loop.
When that function returns, the file is closed. One file is open at a time, also with
20,000 slips.

A defer below a for is a good reason to stop and look. Then ask which function it
belongs to. Without the func() around it, all 20,000 files would stay open until
TotalWeight returns. On a system with a lower limit, os.Open would fail. The brackets
after the closing brace make the call, and they are easy to overlook. Many people give
the inner part a name, such as readSlip, which does the same and is easier to test. In
real code you see both forms.

## 3
verdict: depends
cue: untrusted-input
The fact that flips it is who chooses the text in island. If the program takes it from
its own list of islands, only timetables can be read. If it comes straight from the
address of the page, a visitor can send ../invoices/2026-03. filepath.Join works out the
dots, and the invoice arrives as a timetable.

The ending .pdf keeps other kinds of files safe, and that can look like a check.
Follow the value back to where it enters the program. os.OpenRoot gives a folder that
nobody can leave with dots, and then the question does not come up. In real code the
list of islands is often in the first caller and missing in the second.

## 4
verdict: broken
cue: query-per-item
The loop runs one query for each passenger. For 900 of them that is 900 times 40 ms,
or 36 seconds, and the crew has three. No single query is slow.

On a developer's machine the database is next to the program and a query takes a
fraction of a millisecond, so the page opens at once. One query that joins tickets and
passengers takes 40 ms. In real code the query is hidden in a method with a harmless
name, as here, and the loop may be in a template.

## 5
verdict: broken
cue: repeated-effect
If the answer takes longer than five seconds, the update may have worked and the card
company calls anyway. points = points + ? then adds the same euros a second time.

Look at the statement and ask what happens if it runs twice. Here the result is
another one, so the program has to remember which payments it has seen: a table of
payment numbers with a unique constraint, written in the same transaction. This
function does not even receive the number of the payment. If the company promised to
call exactly once, the code would be right, but hardly any company does. In real life
customers do not complain about too many points, so it takes a while.

## 6
verdict: depends
cue: bytes-not-characters
The fact that flips it is whether a plate can have a letter outside A to Z. With only
plain letters, digits and dashes, one character is one byte and the card shows the first
eight. In "LÖ-AB 1234" the Ö takes two bytes. The cut at byte 8 then leaves "LÖ-AB 1",
which is seven characters, although the card has room for "LÖ-AB 12".

Two cars can now get the same card. Cutting []rune(plate) works for all of these. Ask
who types the text and what they may type. In real code such a rule is decided somewhere
else, in the form that takes the booking, and it changes when the first foreign customer
complains.

## 7
verdict: fine
cue: query-per-item
A query in a loop is worth a look, and then you multiply: how many turns, and how long
is each? Four ferries at 40 ms are 160 ms, once a minute, on a screen that nobody waits
for. The type [4]string says that there will not be more.

One query with IN would save 120 ms and make the code a little longer. That is a
matter of taste here. The answer flips when the list grows with the business, for
instance with one entry for each passenger or each booking. In real code the number is
seldom written in the type. Ask where the list comes from, and how long it will be in
two years.

## 8
verdict: depends
cue: breaking-change
The fact that flips it is whether anybody else reads the answer. If the website is the
only reader, both sides change together and nothing breaks. If there is an app on the
phones of the passengers, it still looks for delay, finds nothing and shows every
ferry as on time.

An old app does not get an error. A missing number is 0 there, which is the
worst possible value for a delay. If you are not sure who reads an answer, send both
fields for a while. The log of the web server shows who asks for it. In real companies
the answer to "does anybody use this?" is often a program that somebody wrote three
years ago.

## 9
verdict: fine
cue: repeated-effect
A second call sets paid to TRUE on a ticket where it is TRUE already. The result is the
same after one call and after five, so it does not matter how often the company calls.

An effect like this is called idempotent. The word to look for is SET with a fixed
value, in contrast to a value that is worked out from the old one, such as a counter
plus one. Two things would flip the answer: a mail to the customer in the same
function, which would then go out twice, or a ticket that can become unpaid, because a
late message would set it back to paid. In real code it is often the second line of
such a function that is not safe to repeat.

## 10
verdict: broken
cue: unclosed-resource
Do returns a response with a body also for a 503. The function returns above the
defer, so nobody closes that body, and its connection is neither used again nor given
back. During the night that is one more every ten seconds, about 360 in an hour.

By day the defer works. Read what stands between the line that opens something and the
line that closes it. A return in between is a leak, unless it is the check of the error
from Do, where there is no body.

A client with a timeout, or a ctx with a deadline, would close the forgotten connection
when the time is up. This client has neither. In real programs the first sign
is often "too many open files" somewhere else.
