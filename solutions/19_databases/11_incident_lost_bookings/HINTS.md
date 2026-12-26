Hints for this exercise, from far to near. Take one at a time.

## Put the two lists side by side

Compare the IDs in the notes with the IDs in the log, night by night. Then look for a
member who is in one list and not in the other, and ask what is different about them.

## Two things are lost, in two tables

A clean-up of the bookings cannot empty a locker. Look for one event that does both. Read
the tables in store.go: what has to happen to a row of members for its bookings to
disappear? Then go through the statements that write to members.

## What SQLite does with a row that is in the way

https://sqlite.org/lang_conflict.html describes each word that can follow INSERT OR. Read the
part about the one that is used here, slowly, and look for a verb you did not expect.

## A write that keeps the row

The row of a known member has to stay the same row and get two new values. Either Sync
already knows which members are new and which are not, or the statement decides it:
https://sqlite.org/lang_upsert.html. Leave the foreign keys on, a member who leaves needs them.
