# Predict before you profile

Read report.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the profile shows.

## Which function in report.go do you expect to be the slowest, and why?

The regexp in parse looks like the cost, but it is compiled once and runs
once per row. The time is in known: customers calls it for every row, and
it scans the whole list of customers seen so far. That is quadratic in the
number of customers. A map[string]bool makes it linear.

## Roughly what share of the run time do you expect it to take?

About 90% with 40000 rows and 10000 customers, counting the string
comparisons it calls (memeqbody, memequal). Parsing is a few percent.

## Ready? Write yes below once your answers are final.
yes
