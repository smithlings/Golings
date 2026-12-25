# Predict before you run

Read filter.go and filter_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Nil and empty slices, from 05_slices/08: JSON writes the first as null and the
second as [].

## Where in the code?

The line var out []T in Filter. It makes a nil slice, and when nothing
matches, nothing is ever appended, so out is still nil at the end. Map is
correct because it starts with make. Start Filter with out := []T{} in the
same way.

## Ready? Write yes below once your answers are final.
yes
