Hints for this exercise, from far to near. Take one at a time.

## Look at the fields of Article

The test calls Touch and reads Created and Updated on an Article. See
which of those the Article actually has.

## Promotion needs an embedded field

Fields and methods of Timestamps only show up on Article if Timestamps is
a field of it that has no name. A named field would need a.something.Touch.

## Add Timestamps to Article's fields

List the type Timestamps on its own line in the struct, with no field
name before it. Nothing else needs to change.
