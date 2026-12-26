Hints for this exercise, from far to near. Take one at a time.

## Make a list with three columns

Take each field of Backup. Who writes it, who reads it, and which signal lies between the two? A
field with an empty third column needs work.

## Look at which side of the signal the write is on

A signal covers what was written before it. Put a finger on close(b.done), and read what run does
above and below it.

## The detector is quiet, and one test still fails

Then every access is safe now, and nobody has said who comes first. A lock or an atomic keeps two
goroutines apart. It does not make the reader wait. What does Summary wait for, and what is not
finished at that moment?

## One field changes all the time

The office asks for the current file in the middle of the work, so it cannot wait for the end.
12_goroutines/02 has a tool for that. Hold it only while you read or write the name, and not
while a file is being copied.
