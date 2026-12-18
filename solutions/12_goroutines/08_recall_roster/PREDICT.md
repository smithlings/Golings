# Predict before you run

Read roster.go and roster_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Slices share their array (chapter 05, copying slices). Names returns the roster's own slice.

## Where in the code?

Roster.Names. It returns r.names, so callers sort and write the roster's data. Return slices.Clone(r.names).

## Ready? Write yes below once your answers are final.
yes
