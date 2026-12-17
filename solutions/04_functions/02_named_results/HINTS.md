Hints for this exercise, from far to near. Take one at a time.

## Read the "declared and not used" errors

The compiler complains about width and height inside the two if blocks,
even though the named results have the same names. Think about what
declares a new variable.

## := makes new variables

Inside the blocks, := creates a new width (or height) and a new err that
hide the named ones for the rest of the block. The named results never
get the parsed value.

## Assign instead of declare

You want to store into the variables that already exist. Use plain
assignment in both blocks, and the bare returns then return what you set.
