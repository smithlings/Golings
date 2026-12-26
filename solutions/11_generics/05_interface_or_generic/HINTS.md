Hints for this exercise, from far to near. Take one at a time.

## Look at the calls that do not compile

One call passes a *bytes.Buffer and a *strings.Builder together. What would
type W have to be for both to fit? The other passes a []Release. That is not a
[]Versioned, even though every Release is a Versioned.

## Ask what comes back out

Broadcast only calls Write, and nothing of type W leaves the function. The
caller of Latest wants a Release back, with its Tag, and not just something
with a Version method.

## The two functions swap their tools

Broadcast takes a slice of the interface and loses its brackets. Latest gets a
type parameter with Versioned as its constraint, and returns a T. For an empty
slice, var zero T gives you the zero value of any type.
