Hints for this exercise, from far to near. Take one at a time.

## Look at which test cases fail

Pages with different view counts come out right. The failures are the groups
where several pages have the same count.

## The comparison says nothing about equal counts

When two pages compare as equal, the sort may leave them in whatever order
they happen to arrive in. The report wants a fixed order inside such a
group.

## Add a second key to the comparison

When the views are the same, fall through to comparing the paths in
ascending order. The cmp package has a helper that returns the first of
several comparisons that is not zero.
