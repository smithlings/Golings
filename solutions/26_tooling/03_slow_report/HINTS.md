Ask for one hint at a time. The first three are for stage 1, and the last one is for stage 2.

## Stage 1: measure before you guess

Run the benchmark with a CPU profile written to a file, then open it with
pprof. Name the file cpu.out, next to report.go. The chapter README has the commands.

## Stage 1: read flat, not cum

Flat is the time in a function's own code, cum includes everything it calls.
Sort by flat and take the first line that belongs to this package, ignoring
the runtime and library functions.

## Stage 1: write the name, and nothing else, in ANSWER

The file holds a single function name from report.go. If the top of the
profile is a runtime function, ask which function of ours calls it most, and
check that one with `list`.

## Stage 2: ask a question that does not get slower

For each row the code asks "have I seen this customer?" and answers it by
walking through everyone seen so far. Chapter 07 has a type that answers the
same question in one step. It forgets the order, so keep the list next to it.
