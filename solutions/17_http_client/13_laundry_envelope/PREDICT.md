# Predict before you run

Read laundry.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers, so
you can compare them with what the tests show.

## What do Machines and its caller get today for the second answer in the header, the one with "closed"?

An empty list and no error. machinesResponse has no field for the error, and
encoding/json skips keys that have no field. null leaves Data as it was, which is nil.
So the screen shows a house without machines.

## Three answers have {}, {"data": null} and {"data": 0}. Each is read into a struct with the field `Data int`. Which of them can you tell apart afterwards?

None. A key that is missing leaves the field alone, null does the same with an int, and
0 is what was in it already. All three are 0 afterwards. A Card has the same trouble:
"nothing left" and "nothing sent" look alike. Only a list gives a hint, because [] makes
a slice that is empty but not nil.

## Ready? Write yes below once your answers are final.
yes
