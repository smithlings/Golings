Hints for this exercise, from far to near. Take one at a time.

## Count how many errors Validate can return

Try an order that fails all three rules and see what comes back.

## Each rule returns at once

The first failing rule returns straight away, so later rules never run. The
function can only ever report one problem. errors.Join takes several errors at once,
and a whole slice as errors.Join(errs...).

## Collect, then join

Keep a slice of errors, append one for each rule that fails instead of
returning, and finish with errors.Join (Go 1.20) on the slice. Join ignores nil
values and gives nil for an empty list.
