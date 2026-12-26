# Key

## 1
verdict: broken
cue: zero-or-absent
A query with SUM always returns one row, also when no sale matches. The sum of no rows
is NULL, though, and not 0. Scan cannot put NULL into an int64 and returns an error, so
every Monday the page fails.

The column cannot hold NULL, which makes it easy to believe the result cannot either.
COALESCE(SUM(cents), 0) in the query gives the 0 that the office expects. A
sql.NullInt64 works too. COUNT is different: it returns 0 for no rows, and the same
code with COUNT would be fine. MAX, MIN and AVG behave like SUM. Test data usually has
a sale on every day, so try the empty day on purpose.

## 2
verdict: fine
cue: untrusted-input
SQL glued together with + is a reason to stop and look. Follow order back to where it
comes from. It is one of three texts in this function, or "name". What the visitor
typed is only used as a key to look something up, and never reaches the database.

A placeholder would not work here. ORDER BY ? sorts by a fixed value and not by a
column, so a list of allowed orders is the right tool. The answer flips as soon as an
unknown value is passed on, for example with order = sort in place of order = "name".
It would also flip if the direction were added later straight from the address.

## 3
verdict: depends
cue: repeated-effect
The fact that flips it is a unique constraint on payment_id. ON CONFLICT DO NOTHING
only acts when the new row breaks a rule of the table. With the constraint, the second
message changes nothing. Without it there is never a conflict, both rows go in, and the
board counts the gift twice.

The statement reads as if it took care of repeats, so nobody asks. The Go code cannot
tell you: look at the migration, or at the real table, since the two can differ. A
primary key that is just a counter does not help. Naming the column, as in ON CONFLICT
(payment_id) DO NOTHING, is safer, because the database then refuses the statement when
the constraint is missing.

## 4
verdict: depends
cue: error-identity
The fact that flips it is the verb in memberName. With fmt.Errorf("card %s: %w", card,
err) the new error keeps sql.ErrNoRows inside, errors.Is finds it, and the reader shows
the friendly text. With %v only the words are copied. The message reads exactly the same,
errors.Is says no, and every foreign card gets "out of order".

errors.Is looks like the careful choice, and it is, but it can only find what was kept.
You cannot tell from the caller or from the log. Open the function that makes the error,
or write a test that scans an unknown card. A known card tests nothing here. In real code
the %v often sits two layers down, in a helper that nobody has opened for years.

## 5
verdict: broken
cue: untrusted-input
The browser normally sends numbers, but anyone can write the address by hand. An id
like 0) UNION SELECT email FROM members -- turns the label page into a list of all
members. The type []string tells you that nobody has checked these values.

The tick boxes make it feel as if the values came from us. They come from the browser.
Write one ? for each id and pass the ids as arguments. The number of question marks may
be built with strings.Repeat, because it depends only on len(ids). The code would be
safe with an []int64 that was parsed with strconv, since a number cannot carry SQL.
It would also be safe if the text from outside only chose between queries we wrote.

## 6
verdict: fine
cue: check-then-act
There is no transaction and no lock, and none is needed. The condition places >= ? is
part of the UPDATE, and the database runs one UPDATE on a row at a time. If the last
places have gone, no row matches, RowsAffected is 0 and the caller gets false.

The version to worry about reads the places first, compares them in Go and then writes.
Between those two statements another desk can sell. It would flip as well if a second
statement had to succeed together with this one, such as an insert into a table of
bookings. Then both belong in a transaction. A negative number of people would add
places, but the text says the caller has checked that.

## 7
verdict: broken
cue: discarded-error
rows.Next returns false in two cases: there are no more rows, or something went wrong.
The loop ends the same way for both. If the connection drops after 200 of 900 members,
this returns 200 addresses and a nil error. The job reports success, and 700 people get
no letter.

All the errors you can see are handled, and that is what makes it look finished. The
missing one is not returned by any call in the function. After the loop, return emails,
rows.Err(). The habit is worth having for every loop that hides its
error, such as bufio.Scanner with its Err method. With a small table and a local
database it never shows.

## 8
verdict: depends
cue: unbounded-wait
The fact that flips it is how many connections the pool may open. While rows is open it
holds one. The query for the guide needs a second one. With SetMaxOpenConns(1), which
is common with SQLite, it waits for a connection that is only given back when the
loop ends. That never happens, and ctx has no deadline to end the wait.

With no limit, which is the default, or with two connections, the sheet is printed. The
first thing you notice may be the query for each tour, but six small queries at night
hurt nobody. If many copies of this ran at once, any limit could be used up in the same
way. A JOIN needs one query and one connection, and the question goes away.

## 9
verdict: fine
cue: zero-or-absent
Nobody asks artist.Valid, which is usually a mistake. For NULL, Scan sets Valid to
false and String to the empty text. This label treats NULL and an empty text the same
way, so there is nothing to ask. TrimSpace removes the line break that is left over.

Valid matters when the two mean different things. If NULL meant "not researched yet" and
an empty text meant "unknown for good", or if the label had to say "artist unknown" for
one of them, this would be wrong. For numbers it nearly always matters, because 0 is a
real price and a missing one is not. A plain string in place of sql.NullString would
fail on the first NULL.

## 10
verdict: broken
cue: check-then-act
The insert is sent through s.db, on another connection and outside the transaction. It is
stored at once. If the pass is empty, the CHECK stops the UPDATE, the rollback undoes
nothing, and a visit stays in the table without an entry paid for it.

BeginTx, the deferred Rollback and Commit are all there, so the shape looks right. The
mistake is two letters long. Read each statement between BeginTx and Commit and check
the word before the dot. With tx in both places the code is right. A helper method that
uses s.db inside hides the same mistake better, so pass tx to helpers. A test with a
full pass sees one visit and one entry less, exactly as it should.
