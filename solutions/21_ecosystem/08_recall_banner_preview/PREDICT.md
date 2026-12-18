# Predict before you run

Read preview.go and preview_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Strings are bytes, characters are runes (chapter 01, strings and runes). Truncate cuts at a byte offset.

## Where in the code?

Truncate. len(s) and s[:n] count bytes, so a multi-byte character can be split. Cut a []rune instead.

## Ready? Write yes below once your answers are final.
yes
