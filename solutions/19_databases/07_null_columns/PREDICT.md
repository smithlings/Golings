# Predict before you run

Read nullcolumns.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## For a course whose description is NULL, does GetCourse return an empty description or something else?

An error, not an empty string. Scan refuses to put NULL into a string:
sql: Scan error on column index 1, name "description": converting NULL
to string is unsupported. GetCourse returns Course{} and that error.

## Ready? Write yes below once your answers are final.
yes
