# Predict before you run

Read duty.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Only ada and ben are coming. Both call SignOff at the same moment, in two programs. What do the two SELECTs return, how many rows does each UPDATE change, and who is coming afterwards?

Both read "one other guard is coming", which is true at that moment. Each UPDATE changes one row, and
they are two different rows, so neither waits for the other. Both commits work, and
nobody is coming. Each transaction is right when it runs alone. The rule is broken only by the two
together, and no single row shows it. This is called write skew.

## A colleague wants to put the condition into the WHERE of the UPDATE, so that one statement counts and writes, as for the last seat. Does that help here?

No. For the last seat, both statements wanted to change the same row, so the second one waited and
then looked at the row again. Here each statement changes a row of its own. Nobody waits, and
each one counts what was committed when it started, which still includes the other guard. The level
repeatable read does not help either: it notices only when two change the same row.

## Ready? Write yes below once your answers are final.

yes
