# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter, or is in the header. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## os.WriteFile saves the list in one line. At which moments does the file hold neither the old list nor the new one?

From the moment it is opened until the last byte is written. os.WriteFile and os.Create
first cut the old file down to nothing, and the new text comes after that. If the program
stops in between, the old list is gone and the new one is not there.

Going faster does not help. The gap gets smaller, and it is still there on the day the
power fails.

## What is the smallest version that would be useful, and what does it leave out?

Write the new version into a second file, and put it in the place of the old one when
it is complete. os.Rename does that in one step.

It leaves out all that can go wrong on the way: write fails and the second file stays,
two programs use the same second file, and the new file has other permissions than the
old one.

## Where do you put what is not finished yet, and which name does it get?

Into the same folder. The folder for temporary files looks like the right place, and on many
computers it even works. But os.Rename cannot move a file to another disk. It fails there
with "invalid cross-device link", and copying instead brings the gap back.

A dead end that nearly everybody tries is a fixed name such as members.txt.tmp. Two programs
then write into one file. And if you refuse to use a file that is already there, one that a
dead program has left behind blocks every Save from then on. os.CreateTemp finds a name
that is free, and it takes the folder as its first argument.

## The program dies at the worst moment. What is in the folder?

The old list, complete, and next to it a part of the new one under another name. That is
ugly and harmless. After os.Rename it is the new list alone.

The header says that no test can show one step. The computer may write the name to the disk before the
content. After a power cut the new name could then stand for an empty file. That is why
Sync comes before Rename. Close can fail too, for example on a network drive, and then the
file is not complete.

## Ready? Write yes below once your answers are final.
yes
