Ask for one hint at a time. Each is closer to the answer than the one before.

## What is wrong with each one alone?
Nothing. Write the statements of both guards under each other in the order in which they can run, with both
SELECTs first. Each count is true. What you need is a promise about the two together: the
result must be one that is possible when they run one after another. The section "Isolation" in the
README says who gives such a promise and what it asks of you.

## Postgres keeps the promise by saying no
At the level serializable, one of the two transactions ends with 40001. This can happen at any
statement and at the commit. What it has read is old by then, so sending the last statement again does not help. Which part of the
code has to run again?

## The loop
Ask for the level with pool.BeginTx and pgx.TxOptions. Around the whole transaction, from Begin
to Commit, goes a loop: ready when there is no error or one that has nothing to do with 40001 and
40P01, and otherwise a pause and a new try. While it pauses, ctx can end. 19_databases/13_last_seat has a loop of
this shape.
