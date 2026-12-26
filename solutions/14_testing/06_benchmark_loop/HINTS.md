Hints for this exercise, from far to near. Take one at a time.

## Two jobs: a benchmark and a faster Render

The check wants a BenchmarkRender in render_test.go, and wants Render to
allocate at most 20 times per call. Run the benchmark with -benchmem
first to see the number.

## Strings are immutable, so += copies

Each += builds a new string with everything so far, which is one
allocation per row. strings.Builder appends into a buffer that grows
and gives you the string once at the end.

## Setup before the loop, only the call inside

Build 1000 rows before the loop, then write for b.Loop() with a call to
Render in it. In Render, use a strings.Builder with WriteString and
WriteByte, then return its String.
