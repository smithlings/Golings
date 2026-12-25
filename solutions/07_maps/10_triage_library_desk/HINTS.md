Ask for one hint at a time. They say how to look, never which verdict is right.

## Read or write?
For each map in a snippet, mark the lines that read it and the lines that store
into it. Go has different rules for the two when the map or the key is not there.

## Run the range in another order
Go through the map by hand with the entries the other way round. Compare what
comes out, and check it against what the text above the code asks for.

## Say what the lookup hands you
A number, a struct, a slice or a pointer: for each one, ask what a change to it
would reach. Then ask whether a missing key gives you something that a real entry
could also hold.
