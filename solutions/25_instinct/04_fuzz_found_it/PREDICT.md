# Predict before you look

Read fields.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer.

## What do you think the fuzzer's input contains?

A backslash at the end of the first field. The saved file has the user C:\ and
the action export. Encode puts a backslash before a comma, but it does nothing
about a backslash that is already in the text.

## What will Decode return for it?

One field and not two: "C:,export". Encode writes C:\,export. Decode reads the
\, as a comma that belongs to the text, so it finds no separator between the
two fields.

## Ready? Write yes below once your answers are final.
yes
