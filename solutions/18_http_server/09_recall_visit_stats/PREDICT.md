# Predict before you run

Read stats.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A data race: shared state written by several goroutines without a mutex (12_goroutines, mutex).

## Where in the code?

The seen map in Tracker. Middleware increments it and Stats reads it, each from many request goroutines, and nothing locks.

## Ready? Write yes below once your answers are final.
yes
