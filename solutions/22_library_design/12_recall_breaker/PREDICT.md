# Predict before you run

Read breaker.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A value receiver changing a copy instead of the caller's value (06_structs, pointer receivers).

## Where in the code?

The receivers of Allow and Record are (b Breaker), so Record increments a copy of failed and the breaker never opens.

## Ready? Write yes below once your answers are final.
yes
