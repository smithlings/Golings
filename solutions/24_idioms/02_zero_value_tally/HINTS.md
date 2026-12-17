Hints for this exercise, from far to near. Take one at a time.

## Start from `var t Tally`, as a caller would write it

The test declares a Tally with no constructor and calls Add. Think about
what the map field holds at that point, and what the test calls Total.

## A method named for the field, and a zero value that works

In Go the accessor for total is just Total, and a setter that only assigns
is not needed since Add can do the work. The zero value rule means the first
write must cope with the map not existing.

## Remove the Java habits

Delete NewTally, GetTotal and SetTotal. Add a Total method, make Add create
the map if it is nil, and let Add increase the total directly.
