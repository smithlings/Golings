# Predict before you run

Read registry.go and registry_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which line of the test is the first to panic: r.Handler("/health") or r.Register("/health", "healthz")?

r.Register. Reading a nil map is fine and returns the zero value "".
Only the write panics.

## Ready? Write yes below once your answers are final.
yes
