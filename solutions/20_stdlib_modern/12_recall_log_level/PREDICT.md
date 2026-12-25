# Predict before you run

Read level.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

The comma ok form, from 07_maps/01: a missing key looks like a real value
unless you ask.

## Where in the code?

The line level := levels[strings.ToLower(name)] in NewLogger. For a name that
is not in the map it gives the zero Level, and that is Info. So "verbose"
gives a logger for Info and no error. Write level, ok := and return an error
when ok is false.

## Ready? Write yes below once your answers are final.
yes
