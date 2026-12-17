Hints for this exercise, from far to near. Take one at a time.

## Call Parse twice
Run the test, which calls Parse more than once and with different arguments.
See what the global flags do then.

## The global flag set is shared state
It reads os.Args, exits on bad input and cannot register the same flag twice.
A flag.FlagSet from flag.NewFlagSet is local to the call and parses the slice
you give it, and its error mode decides whether you get an error back.

## A new FlagSet inside Parse
Create a FlagSet with the ContinueOnError mode. Define the flags on it, with
timeout as a duration flag, call its Parse with args, return any error, and
fill Dirs from its Args.
