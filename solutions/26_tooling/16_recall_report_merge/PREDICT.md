# Predict before you run

Read merge.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

What encoding/json does with a number when it does not know the type, from 08_json/05.

## Where in the code?

The report is decoded into a map[string]any, and run := report["run"] uses what comes
out of it. A number in an any is a float64, and a float64 is exact for whole numbers up to
about 9 000 000 000 000 000, 16 digits. The new server uses 19. The numbers of two runs that
began close together become the same float64, and the second report looks like the first one,
sent again.

The code that skips a repeated report is right. It was given the wrong question.

## Ready? Write yes below once your answers are final.
yes
