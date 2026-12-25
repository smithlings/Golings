# Predict before you run

Read script.go and script_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

break inside a switch, from 03_loops/04: it ends the switch, not the loop
around it.

## Where in the code?

The case "quit" in Run. After the break the loop goes on: it adds "quit" to
the result, and then every line after it. Return done there, or put a label on
the loop and break to it.

## Ready? Write yes below once your answers are final.
yes
