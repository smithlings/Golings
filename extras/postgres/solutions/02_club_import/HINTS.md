Ask for one hint at a time. Each is closer to the answer than the one before.

## Which row does the message name?
The import does not stop at the bad row. It stops at the next one, which is good. So the fault is
not in that row. Look at what the failed statement has left behind.

## You need something smaller to roll back
After an error, a transaction in Postgres takes only a rollback. A rollback of everything
loses the rows that were good. SQL has a point inside a transaction to which you can go back. It is
called a savepoint.

## A transaction inside a transaction
In pgx, Begin is also a method of a transaction. There it sets a savepoint. Its Rollback goes back to
that point and leaves the outer transaction usable, and its Commit gives the point up. Which
statement belongs between the two, and how often in the loop?
