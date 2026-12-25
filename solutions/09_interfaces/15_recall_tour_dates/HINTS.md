Hints for this exercise, from far to near. Take one at a time.

## Look at what is written
Compare the JSON in the failing test with the one in the header. Which part of a concert is there, and in which form? Which
function in this package writes exactly this?

## Who is asked first?
Before encoding/json looks at the fields of a value, it asks whether the value can write itself. 08/08 has the name of that method.
Can a Concert do that? You did not write it for Concert, so where could it come from?

## Where does Before come from?
Next calls c.Before(today), although nobody wrote a Before for Concert. Find out why that compiles, and what else comes the same
way.
