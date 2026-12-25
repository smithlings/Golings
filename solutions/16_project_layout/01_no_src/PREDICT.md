# Predict before you run

Read testdata/project, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does `go run ./src` work inside testdata/project as shipped?

Yes. It prints the two open items, "renew passport" and "book dentist". For
the go command src is a folder like any other. The layout works, it is only
not what Go programmers expect.

## What is the import path of the todo package as shipped?

github.com/acme/todo/src/todo. An import path is the module path plus the
folders below it, so src becomes part of it. Everybody who imports the package
has to write that extra word, and it says nothing.

## Ready? Write yes below once your answers are final.
yes
