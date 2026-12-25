# Predict before you run

Read clone.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## What does Header return for the packet CA FE BA BE 01 02 03, as shipped?

An empty slice, without a panic and without an error. copy moves as many elements as the shorter
of its two slices has. out is nil, so its length is 0, and copy moves 0 bytes. It never makes room.
append does that, and so does slices.Clone.

With out := make([]byte, 0, 4) it would be the same: copy asks for the length and not for the
capacity.

## A log has 100,000 lines of 80 bytes. The server keeps only LastLines(log, 3) and drops the log. How many lines stay in memory?

All 100,000 of them, about 11 MB. log[n:] is a window onto the array of the log. The garbage
collector frees an array as a whole, and the window still points into it. The three lines
that the page shows need 240 bytes. With a copy of the three, 11,211 KB became 6 KB (Go 1.27).

A capacity limit, log[n:len(log):len(log)], does not help. It stops append from writing into
the array, and the array is the same one.

A string is a window as well. When strings.Split has cut the lines out of one large text, the three
lines still hold all of it, 7.8 MB here. Then clone the slice and each line, with strings.Clone.

## When is a window without a copy just right?

Most of the time: when it lives as long as the big slice or shorter, and nobody writes through it. A
function that adds up log[n:] and returns a number needs no copy. Copy when you keep a small
part of something large, or when somebody else will write into the array, as a server does with
the buffer that it reads packets into.

## Ready? Write yes below once your answers are final.

yes
