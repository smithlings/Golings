Ask for one hint at a time. Each is closer to the answer than the one before.

## Write down who holds what
For each statement of Migrate, look up in the README what others can do meanwhile. Then ask how long the
lock is held: until the statement ends, or until the transaction ends? ADD COLUMN alone takes no
time. What comes after it in the same transaction?

## The index
There is a way to build it while others write. It does not work in a transaction, so the index needs a
step of its own. If this step is stopped, something is left behind that has the right name and is of no
use. IF NOT EXISTS looks only at the name.

## The queue
The report disturbs nobody, and ALTER TABLE only waits. But everybody who comes later stands behind the ALTER
TABLE. It has to leave the queue after a while, let the others through and come back. There is a
setting for the first part and a code for the error, 55P03. The second part is a loop.

## A setting stays on its connection
SET through the pool changes one connection, and the next statement may get another one. Whoever
borrows the first one later finds your setting on it. SET LOCAL ends with the transaction. DROP INDEX
is in the table of the README too.
