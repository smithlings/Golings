Hints for this exercise, from far to near. Take one at a time.

## The loader runs once per call

Config calls loadConfig every time, so the load counter climbs, and with
many callers at once that counter is itself raced on.

## Wrap the loader so the first call runs it

sync.OnceValue takes a function and returns a function. The first call runs
the wrapped one, and every other caller, concurrent or later, gets the same
stored result.

## Config becomes that wrapper

Replace the function literal with sync.OnceValue applied to loadConfig.
The type of Config as a func returning the map stays the same.
