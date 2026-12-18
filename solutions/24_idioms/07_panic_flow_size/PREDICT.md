# Predict before you run

Read size.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does ParseSize("512") return, and why?

0 and a nil error. The digit loop runs off the end of a string with no
unit and panics with index out of range. The recover catches it, but only
sets err for a badSize, so the runtime panic is swallowed and the zero
results are returned.

## What does ParseSize("") return?

Also 0 and a nil error: s[0] panics on the empty string the same way. An
empty size reads as zero bytes, with no sign that anything went wrong.

## Ready? Write yes below once your answers are final.
yes
