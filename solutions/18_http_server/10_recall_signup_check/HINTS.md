Hints for this exercise, from far to near. Take one at a time.

## The user sees one mistake per submit

Post a form with all three fields wrong and read what Validate returns.
Count how many of the rules it actually looks at.

## The function leaves at the first failure

Each check returns as soon as it fails, so the later checks never run
for a form that fails an early one.

## Collect, then report

Keep going after a failure, gather every error that applies, and return
them as one value that errors.Is still looks inside. The handler's
err.Error() then has one line per problem.
