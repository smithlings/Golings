# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Copying a struct, from 06_structs/02: the copy has its own fields, but a slice
field still points to the same array.

## Where in the code?

The loop in Move, where it assigns to p.Dirs[i].Path. p is a copy, but p.Dirs
points to the caller's array, so the caller's plan changes too. Set p.Dirs =
slices.Clone(p.Dirs) before the loop.

## Ready? Write yes below once your answers are final.
yes
