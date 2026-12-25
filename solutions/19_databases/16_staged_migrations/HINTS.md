Ask for one hint at a time. The first is for stage 1, the next two are for stage 2, and the last one is for stage 3.

## Stage 1: who has to remember?
A variable is gone after a restart, and a file next to the program does not know which database
it belongs to. A backup of the database should bring its own state with it. So what is the
best place for the note that step 3 has run? It is all right if Migrate needs a table of its own.

## Stage 2: two things that belong together
Look at the moment after the step and before the note that it ran. If the program stops
there, the step runs again. The other order loses a step instead. 19_databases/06_transactions
had the same problem with two wallets.

## Stage 2: what the transaction has to hold
One transaction for each step, and in it the SQL of the step and the note. Everything between
its begin and its commit goes through the tx, also the note. If you send BEGIN and ROLLBACK
yourself, think of a ctx that has ended: which ctx does the ROLLBACK get?

## Stage 3: how old is your answer?
Migrate asks whether a step has run, and then takes the lock. In between, the other server can
do that step and all the others. A mutex does not help, because the other server is another
program. While you hold the lock for writing, an answer from the database cannot become old. So what has to
come first?
