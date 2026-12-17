Hints for this exercise, from far to near. Take one at a time.

## It works, but slowly and not on failure
The sizes come out right in order. The test also checks how many fetches
overlap and how fast an error returns.

## An errgroup is a WaitGroup that can fail
Go runs a func() error, SetLimit caps how many run at once, and WithContext
gives a context that is cancelled on the first error. The fetches only stop
early if they are given that context.

## Group, limit, one slot per index
Create the group with WithContext and set the limit to 3. Start each fetch
with g.Go, passing the group's context and writing into sizes[i]. Wait and
return the error, or the sizes.
