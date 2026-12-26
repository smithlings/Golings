# Predict before you run

Read config.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with ours at the end.

## As shipped, with v1: what does Parse return for {"workers": 4, "workers": 8}?

A Config with 8 workers and no error. v1 takes the last one. If the first line in the file
is the one that somebody checked, nobody hears that another one won.

## Somebody only swaps the package for v2, without any option. What does Parse then return for {"Workers": 4}?

A Config with 0 workers, and no error either. v1 found the field in spite of the capital
letter and gave 4. v2 compares the names exactly, so to v2 "Workers" is a name that no field
has, and it skips such names without a word.

So the stricter package makes this case worse at first: a setting that worked is lost, and
the program starts with 0 workers. That is why a move to v2 needs a look at the files that
people really have, and here an option that refuses unknown names.

## Ready? Write yes below once your answers are final.
yes
