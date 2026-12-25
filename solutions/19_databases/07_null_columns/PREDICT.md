# Predict before you run

Read nullcolumns.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## For a course whose description is NULL, does GetCourse return an empty description or something else?

Something else: an error and an empty Course. A Go string cannot hold NULL, so
Scan refuses with "converting NULL to string is unsupported". The whole course
is lost, title included. A *string can hold NULL, as nil.

## Ready? Write yes below once your answers are final.
yes
