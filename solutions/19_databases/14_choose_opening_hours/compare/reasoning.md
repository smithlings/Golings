Until now everybody wanted one pharmacy and its whole week. The button asks the
other way round: one moment, and all pharmacies.

{b} hands that question to the database. The hours are columns, so they can stand in
a WHERE, and an index on the day finds the few rows that matter. {a} has the hours in
a text that means nothing to a plain WHERE. It reads all pharmacies, decodes every
week and throws most of it away.

Both have to get the same hard part right: a night that began yesterday. {b} says it
in SQL, {a} in Go, and neither place saves you from forgetting it. A Go function is
easier to test alone.

Measured with Go 1.27 and SQLite on a laptop:

                                        {a}        {b}
    400 pharmacies, Sunday 23:00        4.4 ms     0.7 ms
    400 pharmacies, Monday 10:00        4.3 ms     1.4 ms
    20,000 pharmacies, Sunday 23:00     220 ms     30 ms
    20,000 pharmacies, Monday 10:00     190 ms     74 ms
    the page of one pharmacy            0.06 ms    0.12 ms

So with 400 pharmacies {a} would live with the new button too. 4 milliseconds are no
reason to rebuild anything. On Monday morning the gap is small because nearly
everybody is open, and an index cannot leave much out. The last line shows
what {a} was built for: one row, one page.

Another change would have gone the other way. If a Span gets a note such as "ring the
bell", {a} needs one more field in the struct, and old rows can still be read. {b} needs a
new column in a table that is in use, and three more places in Go. And {a} saves a week in
one statement, while {b} needs a transaction so that nobody sees half of it.

There is something in between: SQLite and Postgres can look into JSON, with
json_each for example. That helps for a report once a month. If a page asks all the time,
rows are the simpler answer.

Ask who will want a part of it. What is always read and written as a whole can stay
whole. What somebody searches, counts or sorts by wants a column of its own.
