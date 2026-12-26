# Key

## a
cost: 2 minutes
Nothing from this page, today or in any week since September. The log does work: it has
two entries from last night, both from the yearly report. So no single query of the
pupil list has taken longer than 100 ms.

## b
cost: 1 minute
These two lines are the only requests between seven and ten past seven this morning:

    07:02:11 GET /branches/leeds/pupils 200 total=9.1s db=8.8s
    07:03:40 GET /branches/york/pupils  200 total=0.25s db=0.2s

The time goes to the database, or to the way there and back. The log does not say whether
that was one slow query or many quick ones.

## c
cost: a day, and a night of maintenance
The page takes 8.9 seconds in place of 9.1. The processor of the new machine is never
above 3%. The old one was not busy either, as the message already said.

## d
cost: half a day
You find two queries that could use an index. One belongs to the yearly report and the
other to the search for old invoices. The queries of the pupil list all have theirs. You
also passed the right line, and did not notice it, because you were reading for indexes.

## e
cost: 1 hour
The log of the test has 1,801 lines for Leeds and 41 for York:

    SELECT id, name FROM pupils WHERE branch = ? ORDER BY name
    SELECT day, teacher FROM lessons WHERE pupil_id = ? ORDER BY day LIMIT 1
    SELECT day, teacher FROM lessons WHERE pupil_id = ? ORDER BY day LIMIT 1
    ...

On your laptop, with the database next to the program, the whole page takes 0.5 seconds.

## cause 1
verdict: wrong
It fits the message: a table without an index gets slower with every pupil, and Leeds has
the most. A processor below 5% does not rule it out, because a query that waits for the
disk or keeps one of many cores busy hardly shows in that number. It would be one query
that runs for seconds. Which check shows you every query that takes that long?

## cause 2
verdict: right
The page asks for the pupils once and then for the first lesson of each, which makes 1,801
queries. At just under 5 ms for each one, most of it the way over the network and back,
that is 8.8 seconds. York needs 41 queries and 0.2 seconds. Each query is quick, so
nothing on the database looks wrong.

One query with a JOIN, or a second one that fetches the lessons of the whole branch,
needs one or two trips to the database in place of 1,801. In real code the loop is often
hard to see, because the query hides in a method such as pupil.FirstLesson() that is
called from the template.

## cause 3
verdict: wrong
Requests that wait for a connection are slow although each query is quick. It would come
and go with the number of people in the system, and it would hit every page that needs the
database, York's list too. Which check shows how many requests there were at the time of a
slow one?

## cause 4
verdict: wrong
A template with 1,800 lines does more work than one with 40, so it fits the message. The
time would then go to the web server, after the last answer from the database. Which check
tells you how the nine seconds are divided between the two?

## order
moves: b, a
cue: query-per-item
The first question is where the nine seconds go, and a log that already exists answers it
in a minute. 8.8 of the 9.1 seconds belong to the database, so the template can save 0.3
at most. No other request came in at that time, so nobody else held a connection. Two
ideas are left, one slow query or many quick ones. The slow query log keeps everything
over 100 ms and has nothing from this page, which leaves many quick ones.

If the time had been outside the database, you would look at the template next. The test
that logs every call shows the loop directly and finds the line for the repair, at the
price of an hour. A bigger machine leaves the way over the network as long as it was.
