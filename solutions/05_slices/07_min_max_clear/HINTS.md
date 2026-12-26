Hints for this exercise, from far to near. Take one at a time.

## Three different bugs

Take a value above hi and follow Clamp by hand. For Quietest, ask what
lowest is before the loop looks at the first counter. For Reset, ask who
sees the assignment.

## What goes wrong

Above hi, Clamp returns the wrong end of the range. In Quietest, no
counter is below 0, so the start value always wins. Reset cuts off the
end of its own copy of the header, and no element changes.

## The built-ins

Clamp is the larger of v and lo, limited to at most hi. Quietest can
start with the first counter and take the min in each round. For Reset, a
part of a slice shares its elements with the whole, and clear works on a
part too.
