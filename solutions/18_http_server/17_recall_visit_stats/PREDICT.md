# Predict before you run

Read stats.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A data race, from 12_goroutines/02: several goroutines use one variable
without a lock.

## Where in the code?

The map seen in Tracker. Middleware writes to it and Stats reads it, and the
server runs every request on its own goroutine. Add a sync.Mutex to Tracker
and lock it in both places.

## Ready? Write yes below once your answers are final.
yes
