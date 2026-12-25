Hints for this exercise, from far to near. Take one at a time.

## Count first

Run the benchmark with -benchmem and read the last column. Then run the build
with -gcflags=-m and look for the lines of log.go in its output. Every piece
of the line is a string of its own before it becomes part of the line.

## Build the line in one place

One []byte can take all the pieces, one after the other. append accepts a
string after a []byte if three dots follow it, `b = append(b, s...)`, and time.Time and the strconv package have methods
and functions whose names start with Append. None of them needs a string in
between.

## Decide who owns the slice

A new slice with enough room for each line is one allocation, and that is
within the limit. Using one slice for every line is none, but then everything
that still points into it changes with the next line. Look at who keeps a
line after Write returns, and at what the mutex has to protect now.
