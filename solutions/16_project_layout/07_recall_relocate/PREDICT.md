# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Copying a struct is shallow. Plan was copied into Move, but the Dirs slice
header inside it still points at the caller's array.

## Where in the code?

The loop in Move that assigns to p.Dirs[i].Path. It writes through the
shared backing array, so the caller's plan is edited as well. Move needs its
own copy of Dirs before changing it.

## Ready? Write yes below once your answers are final.
yes
