Hints for this exercise, from far to near. Take one at a time.

## Two phases
Import is a stub. The header asks for checking everything first and only then
saving, so build it in those two steps.

## Validate and build, then save in a group
In the first loop trim each name, return an error wrapping ErrInvalidName
with the index for a blank one, and make the Student with a new version 7
UUID. Nothing has been saved at that point.

## An errgroup with a limit of four
Create the group with WithContext, set the limit to 4 and start one save per
student, passing the group's context. After Wait, return the first error, or
the students in input order.
