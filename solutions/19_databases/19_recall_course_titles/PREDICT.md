# Predict before you run

Read titles.go and titles_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Length and capacity in make, from 05_slices/02.

## Where in the code?

The line out := make([]string, n) in Titles. It makes n empty strings, and
append adds the real titles after them. The result is twice as long as it
should be, and its first half is empty. Write make([]string, 0, n).

## Ready? Write yes below once your answers are final.
yes
