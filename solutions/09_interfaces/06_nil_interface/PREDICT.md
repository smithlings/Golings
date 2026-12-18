# Predict before you run

Read validate.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Is Validate("ada@example.com") == nil true or false as shipped?

False. err is a nil *ValidationError; returned as error it carries the
type *ValidationError, so the interface is not nil.

## What would calling .Error() on that result do?

Panic with a nil pointer dereference: the method runs with e == nil and
reads e.Field.

## Ready? Write yes below once your answers are final.
yes
