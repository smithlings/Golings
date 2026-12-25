# Before you change it

Read guide.go, write your answer under the question and save. The runner does
not run the tests until the question has an answer. It keeps your first
answer, so that you can compare it later.

## What else could go wrong with this change?

Until now the page remembered nothing. The places never change, so all requests
can read them together. The list of searches is the first thing that one visitor
writes and another reads, and net/http answers every request in its own goroutine.
Without a lock, two searches at the same moment both start from the old list, and
one of them is lost. Adding a search and copying the list for the page belong in
one step. In two steps, the search of somebody else can come in between.

There are smaller things too: a visitor can type HTML, the list must not grow for
ever, and a page without a word is not a search. And from now on, everybody can
read what others search for.

If you thought of the visitors who come at the same moment before a test told
you, that is what this exercise is for. The change request did not say it either.

## Ready? Write yes below once your answers are final.
yes
