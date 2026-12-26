Ask for one hint at a time. The first is for stage 1, the next two are for stage 2, and the last one is for stage 3.

## Stage 1: who decides that a table is free?
The answer to a question can be old by the time you use it, because the other computer does
not wait for your Go code. The database is the only place that both of them share, so let it
check and book in one statement. The text above says which rule can refuse a row. RowsAffected
tells you whether a row was added. Ask it before you ask for the id.

## Stage 2: when do two bookings meet?
Draw two bars on paper and move one along the other. There are two ways not to meet: the
first ends before the second begins, or the other way round. Turn this sentence around and you
have the condition. Times such as 18:30 can be compared as text. Can a UNIQUE rule say this?

## Stage 2: still one statement
INSERT INTO ... SELECT ... WHERE NOT EXISTS (SELECT 1 ...) adds a row only if a second query
finds none. The check and the change are together again, and RowsAffected still tells you
what happened.

## Stage 3: what is in the way?
An UPDATE can have the same condition after WHERE. But a booking that should begin an hour
later meets itself in the old place. If the UPDATE changed nothing, there can be more than one
reason. And think of the power: after each single statement, ask what is in the database if
nothing more comes. A row that you delete and add again also gets a new id.
