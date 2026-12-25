10_errors/07_join_errors

Somebody who fills in a form wants to correct everything in one go. With one
error per answer, three mistakes cost three requests. errors.Join keeps the
errors separate inside: errors.Is still finds each of them, and the text has
one line for each. It returns nil when there was no error.
