# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Say it in your own words: what must never happen, and what must not happen either?

The key must never arrive, not even when each piece looks harmless. And text must not
stay behind: people watch the log, and it never ends.

The two pull in different directions. Waiting makes the first one easy, and the second
one forbids it. So the question is how little you can wait.

And the text can come together without you. "s3cs3cret" goes out as "s3c***". When the disk
loses exactly the stars, and "ret" comes next, the key stands in the log. So after a gap
the Masker writes a mark first, and nothing on the two sides can touch.

## What is your first idea, and which two pieces of text break it?

The code as shipped replaces the key in each piece. "pay with s3c" and "ret now" break it,
because neither has the key in it.

The usual next idea is to collect everything and replace at Close. It is right for a
file and useless here. The one after that, to wait for the end of the line, is better,
until somebody logs a megabyte without one.

## A piece has just arrived. What do you know about it now, and what will you only know later?

You know whether there is a whole key in it. What you do not know yet is what its end
belongs to. "with s3c" may go on with "ret" or with "ups". So those three bytes have to
wait, and everything in front of them can go. After "with s3x" nothing has to wait. It is
never more than one byte less than the key, because with all of its bytes there it is a
key.

There is a dead end here. Many people count how many bytes of the key they have seen
and start again from zero at the first wrong byte. "s3s3cret" breaks that: the second s
is a wrong byte for one key and the first byte of the next one. Looking at that byte
again saves this key, but not the key "aab" in "aaab". So look for the longest end of
the text that the key starts with. Or keep it simple and always hold back the last
len(key)-1 bytes, which is just as right.

## What is different at the very end of the log?

While the log goes on, the bytes that wait go in front of the next piece, and you look at
the two together, as if they had arrived at once. That has to be a copy. The caller uses
its slice again as soon as Write returns (05_slices/04). And Write returns len(p)
although some of it waits: it has taken care of all of p (09_interfaces/11).

At the end nothing more comes, so what waits was no key, and Close sends it. That is a
write, and it can fail, so Close returns the error (10_errors/09).

## Ready? Write yes below once your answers are final.

yes
