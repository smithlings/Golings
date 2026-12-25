# Predict before you run

Read the ticket in sync.go, then findings.txt and the three files. Write your answer
under each question and save. The runner does not run the tests until every question
has an answer. It keeps your first answers, so you can compare them with what the
tests show.

## What do the members in the notes have in common, and what does the program do with them at night?

They are the ones that the log lists under changed. Only 118 is on that list and not in the
notes. Perhaps that member had nothing to lose, or has not come to the counter yet. For a
changed member the sync called saveMember, which wrote with INSERT OR REPLACE. That is no
update. SQLite deletes the row that is in the way and puts in a new one. The new row has
only the three columns that the statement names, so the locker is empty. And the deleted row
takes the bookings with it, because bookings refers to members with ON DELETE CASCADE.

## In which file and line does it begin, and why does the log not show it?

In store.go, in the INSERT OR REPLACE of saveMember. The log counts what Sync decided to do.
Sync decided on a change, and that is what it wrote down. The delete happened inside the
database, in the middle of a statement that looks like a harmless write.

## Which clue points somewhere else, and what speaks against it?

The clean-up by hand on Tuesday. It really deleted 5120 bookings. But it took only days
before 2026, and the missing ones are in March. Member 305 lost three bookings on
Monday, a day before it. It cannot explain the lockers either, since those are in another
table.

## Ready? Write yes below once your answers are final.
yes
