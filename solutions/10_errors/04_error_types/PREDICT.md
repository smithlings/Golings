# Predict before you run

Read signup.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does BadField(Validate("ada.example.com", 30)) return as shipped?

"", the empty string. Validate wraps the *FieldError with %w, so the error it
returns has another type, one that belongs to the fmt package. The type
assertion looks only at this outer error, so ok is false. There is no panic,
because the form with ok never panics.

## Ready? Write yes below once your answers are final.
yes
