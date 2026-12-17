# Idioms: code that reads the way Go readers expect

Earlier chapters accept any code that passes. This one does not. Each
exercise ships code that compiles and mostly works, and the test fails it
on two things: a check that reads the source for a habit Go programmers
avoid, and an edge case the untidy version gets wrong. The two usually go
together. Untidy code is where bugs hide, and rewriting it the way Go is
usually written often fixes a bug you had not found yet.

The failure message names the problem, not the fix. Working out the fix is
the exercise.

Some exercises have a `PREDICT.md`. The runner does not run their tests
until you answer its questions, and it keeps your first answers in
`.golings/predictions/` so you can compare them with what happened.

Idioms belong to one language. A habit that is right in Java or Python can
be a smell in Go, and the other way round. When you move to a new language,
find out what its own programmers expect before you write much of it:
read its style guide and some of its standard library.

Further reading: [Effective Go](https://go.dev/doc/effective_go) and
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
