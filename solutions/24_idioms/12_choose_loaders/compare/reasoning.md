Plain duplication wins here, and it is the less tidy of the two.

{a} has two loops that look alike, and until now that looked like waste.
The change touches only one of them: Weights learns to skip lines and keep
going after an error, and Ports is not opened at all. Nothing can break
Ports, because it shares nothing with Weights but a habit.

{b} had one loop for both, and the change is in the middle of that loop.
The only way to give one caller a different loop is a switch, and
`lenient bool` is that switch: two behaviours in one function, chosen by a
flag at the call site that does not say what it does. Every later quirk of
either file adds a parameter or another branch, and each one has to be
checked against the other caller. The two loaders had the same shape only
because they had not been asked for anything different yet.

{b} is the better start when the change is about the part they share. Say
every error must now carry the file name as well as the line number, or the
list must stop after 100 values: with {a} that is the same edit made twice,
and one copy gets forgotten. With {b} it is one edit in load.

Neither is wrong. Ask whether the next change is likely to hit what the two
loaders have in common or what makes them different. Two copies are cheap
to merge later, but a shared helper with flags is hard to pull apart.
