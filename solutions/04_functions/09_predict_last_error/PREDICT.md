# Predict before you run

Read reach.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## Three addresses fail, each with a different error. What does Reach return as shipped?

"" and nil: no address, and no error. The caller checks err, sees that it is nil, and
prints to nowhere.

## Which line decides that, and why?

if err := ask(address); err != nil. The := makes a second variable that is also called
err. It lives only as long as the if statement. The three errors all go into that
one and are gone in the next round. The err from the first line of the function was
never written to, and that is the one that return sends back.

The compiler complains about a variable that nobody uses, but both are used here.
Some editors can warn when an inner name hides an outer one. go vet does not do
that by default, because hiding a name is often harmless.

## Ready? Write yes below once your answers are final.

yes
