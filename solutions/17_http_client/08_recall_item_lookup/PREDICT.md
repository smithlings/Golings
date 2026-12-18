# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Sentinel errors. A sentinel is matched with errors.Is, because callers
usually get it wrapped with context.

## Where in the code?

The err == ErrNotFound test in GetOrDefault. Get wraps the sentinel with
"get item ...: %w", so the value is no longer equal to ErrNotFound and the
branch never runs.

## Ready? Write yes below once your answers are final.
yes
