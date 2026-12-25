# Predict before you run

Read validate.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Is Validate("ada@example.com") == nil true or false as shipped?

false. An interface value holds a type and a value, and it is nil only when
both are missing. err is a nil pointer, but it has the type *ValidationError.
Returned as an error, it carries that type along, so it is not nil.

## What would calling .Error() on that result do?

It panics with "invalid memory address or nil pointer dereference". The method
itself is found and called, because the type is known. Inside it e is nil, and
reading e.Field fails.

## Ready? Write yes below once your answers are final.
yes
