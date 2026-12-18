# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

Sorting structs with slices.SortFunc and a comparison that has tie-breakers (chapter 05).

## Where in the code?

The comparison function in Rank. It compares Views only, so pages with equal Views keep whatever order they arrived in. It needs a second key, Path ascending, for example with cmp.Or.

## Ready? Write yes below once your answers are final.
yes
