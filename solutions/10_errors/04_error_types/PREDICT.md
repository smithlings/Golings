# Predict before you run

Read signup.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does BadField(Validate("ada.example.com", 30)) return as shipped?

"". Validate returns the *fmt.wrapError made by %w, not the *FieldError,
so the assertion fails and ok is false. It does not panic: the two-value
form never does.

## Ready? Write yes below once your answers are final.
yes
