# Predict before you run

Read testdata/project, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does `go run ./src` work inside testdata/project as shipped?

Yes. It prints the open items. src/ is not special to the go tool; it is
just a directory, so the layout is legal, only unidiomatic.

## What is the import path of the todo package as shipped?

github.com/acme/todo/src/todo. The src segment leaks into every import
path, which is the real cost of the folder.

## Ready? Write yes below once your answers are final.
yes
