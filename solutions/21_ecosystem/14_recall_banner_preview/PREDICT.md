# Predict before you run

Read preview.go and preview_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Bytes and characters, from 01_basics/05: len and slicing on a string count
bytes.

## Where in the code?

Truncate, in both len(s) and s[:n]. A character such as é has two bytes, so
s[:n] can cut it in half and leave a broken character at the end. Convert to
[]rune, then count and cut that.

## Ready? Write yes below once your answers are final.
yes
