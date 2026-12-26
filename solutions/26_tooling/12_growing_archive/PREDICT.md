# Predict before you profile

Read archive.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the profile shows.

## 25 files of 1 MB were uploaded, and a garbage collection has just run. How much memory does the Archive hold, roughly?

27 MB on our machine: the files, all of them. After the repair it was 4 KB, so about 170 bytes
for each Entry.

## Which function do you expect at the top of alloc_space, and which one at the top of inuse_space?

alloc_space: strings.Fields, which differentWords calls, with 77 MB of 237 MB. It makes a
list of all 200,000 words of a file. That list is garbage as soon as the function returns.
It costs time, but it is not why the program grows.

inuse_space: readText with 25 MB of 26 MB. It appears in the other list too, further down.

Some lines in both lists belong to the test, which has to make the files first.

## The function at the top of inuse_space made that memory. Is it also to blame that nobody can free it?

No. readText has to read the file, and it keeps nothing. The profile remembers who asked for
the memory, not who still points to it.

You find that by following the value. The string goes from readText to split, and
lines[0] is a piece of it. A piece of a string is not a copy: it points into the same
memory. The title goes into the Entry, the Entry goes into a.entries, and so 7 bytes hold
1 MB. The author and each tag do the same, and one of them is enough. (05_slices/04 has the
same story with a slice.)

## Ready? Write yes below once your answers are final.
yes
