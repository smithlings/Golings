# Key

## 1
verdict: fine
cue: number-edges
For 30 there is one round, and then minutes is 0 and the loop ends. For 31 it is 1 after
the first round, so there is a second one. 0 minutes cost nothing.

It looks as if minutes could go wrong below zero, and it does end at -29. Nobody reads it
after that. The caller does not see it either, because a function gets a copy of a number.
With minutes >= 0 in the condition, 30 minutes would cost 400.

## 2
verdict: broken
cue: number-edges
Each 0.1 is a tiny bit off, and adding them up makes it worse. After 1.7000000000000004
comes 1.8000000000000005. That is not 1.8, so the loop goes on to 1.9 and 2.0, and the
water runs over the edge.

It is mean that this works for some depths. The sum hits 0.7 and 1.2, and misses 0.3 and
1.0, so a pool of 1.2 metres is filled correctly for years. Count in whole steps instead:
for i := range 17 runs 17 times whatever the numbers are, and float64(i+1)/10 is the
level.

## 3
verdict: fine
cue: zero-or-absent
A 0 for "nothing found" is a trap when 0 is also a place, because range starts to count at
0. Here i + 1 is returned, the number on the door. No door has a 0, so the two answers
cannot be mixed up. Without any locker, the loop does not run and the answer is 0 as well.

If the doors began at 0, the desk would send guests away from an empty first locker. Then
a second result, a bool, would be needed.

## 4
verdict: broken
cue: copied-value
t is a variable of its own, and each round puts a copy of the next number into it. The
line t = 0 changes the copy, and the copy is gone when the round ends. The screen goes on
showing -1.

The compiler is content, because t is read in the condition. To change the list, name the
place in it: for i := range temps, and then temps[i] = 0. If the function only counted the
broken sensors, the copy would be just right.

## 5
verdict: broken
cue: bytes-not-characters
The letters are right, and their places are not. The first value of range over a string is
the byte where the character starts, and an ö takes two bytes. For Jörn the r goes into
cell 3 and not into cell 2, so the board shows "Jö rn".

It needs a counter of its own that goes up by one for each letter. The i would be right if
it were used to cut the string, as in name[i:].

## 6
verdict: fine
cue: number-edges
The hours are 22, 23, 0, 1, 2, 3, 4 and 5. After 23 the rest of 24 / 24 is 0, so the clock
starts again, and it comes to exactly 6 because it moves by one whole hour.

With != a loop has only one number that stops it, and that is worth a second look each
time. Here < 6 would be the bug: 22 is not less than 6, so the pump would never start. If
it ran every 3 hours, the hours would be 22, 1, 4, 7, and the 6 would be jumped over.

## 7
verdict: broken
cue: unbounded-wait
continue jumps back to the condition, over the lane++ at the end. At the first closed lane
the number stays the same, and the robot asks about this lane until the morning. All the
lanes behind it stay dirty.

As long as no lane is closed, everything works, so this comes up on the day of the first
repair. In for lane := 1; lane <= lanes; lane++ the last part also runs after a continue,
and the same body would be right.

## 8
verdict: depends
cue: zero-or-absent
What does a 0 in the list mean? If the pool was closed on that day, it is right to leave
it out. If the pool was open and it rained, nobody came, and this day belongs to the
average. Leaving it out makes the number too large.

The code has decided that 0 means closed, and nothing in the text says so. Both can even
be true for the same list, and then the list is what has to change, because one number
cannot say two things. The rest is in order, also the check against dividing by 0.

## 9
verdict: depends
cue: discarded-error
What do these lines say? If the till writes "closed" at the end of the day and then a few
remarks, break is right: all the amounts stand before them. If they are amounts too,
damaged when the till was switched off, for example 4?0, their money is missing, and the
total looks like that of a quiet day.

Nobody hears about it in either case. So the fact is needed first: ask what the till
writes, or open three of the files. If they can be amounts, the caller has to be told,
with an error or with the number of lines that were left out.

## 10
verdict: fine
cue: number-edges
The smaller reading is taken from the larger one, so the difference is never negative and
colder counts like warmer. The loop starts at 1 because each round looks back at the
reading before, and the first one has none. So all pairs are looked at, and nothing
outside the list.

With no reading, or with one, 1 < len(temps) is false at once and the answer is false.
Starting at 0 would ask for temps[-1] and stop the program. A slow change of one degree
each time is not found, and the text does not ask for that.
