# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

The zero value and iota, from 01_basics/03: the first constant of an iota
block is 0, and a field that nobody set is 0 too.

## Where in the code?

The line Public Visibility = iota. Public is 0, so a Package without a
visibility counts as public. So does a word that Parse does not know, because
Parse returns 0 for it. Start the block so that 0 means "not set", for example
with iota + 1.

## Ready? Write yes below once your answers are final.
yes
