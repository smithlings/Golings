# Predict before you run

Read import.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## The list has three members, and the card of the second one is taken. What happens at the INSERT of the third, and who is in the table when Import has returned?

It fails too, although the row is good: "current transaction is aborted, commands ignored
until end of transaction block", with the code 25P02. After any error, Postgres refuses every
further statement of the transaction except a rollback. Import returns that error, and
nobody from the list is in the table, not even the first one. SQLite takes back only the
statement that failed and lets the transaction go on. That is why the code worked before.

## A colleague sends the INSERT through pool and not through tx, and the error is gone. What has the club lost?

The promise that a list is stored completely or not at all. Every INSERT is now a transaction of
its own and is kept at once. If the program stops at line 200, the first 199 are in the table, and the
office sees half a list while the import runs. The next try then refuses these 199 as duplicates.

## Ready? Write yes below once your answers are final.

yes
