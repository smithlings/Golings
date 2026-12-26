Hints for this exercise, from far to near. Take one at a time.

## Take the error message word for word

A context can end in two ways, and each has its own text. Which of the two is in the
log, and who could have caused it? Compare the mail provider's outage with all four
nights, not only with the first.

## Follow the context backwards

Start at Mailer.Send and go back, step by step: which context is it, and what was it made
from? Do this up to the parameter of Run. Write down each place where a new one is made.

## When does the context of a group end?

Read what go doc golang.org/x/sync/errgroup.WithContext says about Wait. The work in the
group needs that context, or a failure no longer stops the other suppliers. What comes
after the group needs the one that Run was given.
