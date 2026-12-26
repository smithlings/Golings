Hints for this exercise, from far to near. Take one at a time.

## The original plan changes after a preview

Run the test and look at the last message: the plan that was passed in
lists new paths after Move returns. Move only meant to return a new one.

## Passing a struct copies it, but not everything in it

The Plan that Move receives is a copy, so changing its Module would
stay local. Its Dirs field is a slice, and a copy of a slice still
refers to the same array of Dir values.

## Give the copy its own array before writing

Before the loop, replace p.Dirs with a fresh copy of itself. The slices
package has a one-call way to do this. The loop can then stay as it is.
