# Predict before you run

Read rename.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with ours when you are done.

## Plan has two steps as it is now. Who gets an error, and for how long? What if the two steps change places?

As it is now, every customer on a server with the first version: it asks for price, and the
column is gone. That begins with the rename and ends when the last server has the new version, so
it takes about an hour, and longer if the release goes wrong. If the steps change places, it hits
the servers with the new version, until the rename.
Both orders fail, because the database changes in one moment and the program does not.

## Think of your own plan. Up to which moment could you still go back to the very first version of the program, without losing a price?

In our plan, until the release of the version that writes only price_cents. Until then
every price is in the old column, and the first version finds all it needs. Afterwards new prices are
missing in the old column. To go back then, you would first have to write both again and copy in
the other direction. That is why people wait for a few days before this release. Once the column is
removed, only a backup has the old state.

## Another shop has one server and closes at 20:00. Would you give it the same plan? What would you do there?

No. Six steps with three releases are a lot of work, and each one can go wrong. With a break of
a few minutes, the two steps are quite all right: stop the program, make a backup, rename the
column, start the new version, look at a price. The old and the new version never run at the same
time, and that was the problem.

The long way pays off if a break costs more than the work, or if you cannot stop
everybody at once: many servers, customers at night, or programs of other teams that use
the same table.

## Ready? Write yes below once your answers are final.
yes
