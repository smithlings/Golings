# Predict before you run

Read ids.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What do the first three calls of one generator from NewIDGenerator("inv") return as shipped?

"inv-1" each time. The line next := 0 is inside the returned function, so
every call makes a new next that starts at 0. A counter that has to survive
between calls must be declared outside that function.

## Ready? Write yes below once your answers are final.
yes
