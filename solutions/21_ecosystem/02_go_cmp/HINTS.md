Hints for this exercise, from far to near. Take one at a time.

## DeepEqual is too strict
Same treats any difference as a difference. Look at which of the three
allowed differences it still rejects.

## cmp takes options
cmp.Equal and cmp.Diff accept options that say what counts as equal. The
cmpopts package has one that skips named fields and one that treats nil and
empty collections as the same.

## Build one option list and use it twice
Make a cmp.Options with IgnoreFields on UpdatedAt and EquateEmpty. Same
returns cmp.Equal with it, and Diff returns cmp.Diff with the same options so
the two always agree.
