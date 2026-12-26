# Predict before you profile

Read report.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the profile shows.

## Which function in report.go do you expect to be the slowest, and why?

known. The regular expression in parse looks expensive, but it runs once per
row. customers also calls known once per row, and known searches the whole
list of customers found so far. With more customers each search takes longer,
so the time grows much faster than the number of rows. A map needs only one
step per row.

## Roughly what share of the run time do you expect it to take?

About three quarters: 73% to 79% in five runs on our machine. That is the cum
column of the profile, which counts the string comparisons that known calls.
In the flat column it is about 30%, and the comparison itself (memeqbody) can
stand above it. Parsing takes about 3%. Your numbers will differ a little.

## Ready? Write yes below once your answers are final.
yes
