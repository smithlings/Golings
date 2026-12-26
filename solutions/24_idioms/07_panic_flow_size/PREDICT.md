# Predict before you run

Read size.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does ParseSize("512") return, and why?

0 and a nil error. After the last digit the loop reads one more byte, past the
end of the string, and that panics with "index out of range". The recover in
ParseSize stops the panic but sets err only for a badSize. So the caller gets
the zero value of both results.

## What does ParseSize("") return?

Also 0 and a nil error, for the same reason: s[0] does not exist in an empty
string. The caller cannot tell this from a real size of 0.

## Ready? Write yes below once your answers are final.
yes
