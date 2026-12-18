Hints for this exercise, from far to near. Take one at a time.

## Measure before you guess

Run the benchmark with a CPU profile written to a file, then open it with
pprof. Name the file cpu.out, next to report.go. The chapter README has the commands.

## Read flat, not cum

Flat is the time in a function's own code, cum includes everything it calls.
Sort by flat and take the first line that belongs to this package, ignoring
the runtime and library functions.

## Write the name, and nothing else, in ANSWER

The file holds a single function name from report.go. If the top of the
profile is a runtime function, ask which function of ours calls it most, and
check that one with `list`.
