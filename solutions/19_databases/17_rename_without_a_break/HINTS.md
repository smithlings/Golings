Hints for this exercise, from far to near. Take one at a time.

## Draw the hour of the release
Write down the two versions that run at the same time, and what each of them reads and writes.
If one writes a column that the other does not read, somebody sees an old price. Do this for
each release of your plan. Your plan can have several releases.

## Two columns for a while
A rename takes the old name away at the same moment in which it brings the new one. If you add
a column instead, both names are there for as long as you like. One UPDATE can set two columns, and
one INSERT can fill two.

## When may you copy?
The old products need a copy of their price. If a server sets a price only in the old column after
the copy, the copy is wrong. So ask before you copy: does every version that still runs write
both? And a price that is already in the new column can be an old one too.

## Change one habit at a time
There are two habits to give up: reading the old column and writing it. While somebody still
reads it, everybody has to write it. So first all servers stop reading it, and in a later
release they stop writing it.
