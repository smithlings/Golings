Hints for this exercise, from far to near. Take one at a time.

## Where n lives

n and err are declared in the if line, so they only exist inside the if and
its branches. The return after the if cannot see n.

## Flip the condition

The if currently handles the failure and leaves the success outside. Make
the if handle the success case instead, and return n from inside it.

## Add the range check

The success case is "no error and a port from 1 to 65535". Put all three
conditions in the if line, then return DefaultPort after it.
