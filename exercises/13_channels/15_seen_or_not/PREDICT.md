# Predict before you run

Read backup.go, then write your answer under each question and save. The runner does not run
the tests until every question has an answer. It keeps your first answers, so you can compare
them with ours at the end.

run is the function of the goroutine that copies the files. Each question is about one read: is
the reader sure to see what the other goroutine wrote? Say what makes it sure, or what is
missing.

## run reads b.disk, which Start wrote.

## Current reads b.current, which run writes.

## Summary reads b.copied after <-b.done, and run wrote it.

## Summary reads b.free after <-b.done, and run wrote it.

## Problem reads b.problem, a plain string, and run wrote it.

## Ready? Write yes below once your answers are final.
