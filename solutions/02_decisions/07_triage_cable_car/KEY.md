# Key

## 1
verdict: broken
cue: discarded-error
For --- Atoi returns an error, so err == nil is false, the whole condition is false, and
the cabins go on. Nobody knows how strong the wind is at that moment, and ice on the meter
does not mean good weather.

The condition looks careful, because it does look at the error. The question is what it
does with it. There are three cases here: too strong, not too strong, and no answer. A
bool has room for two, so the third one falls on one of the sides, and that has to be the
safe one: err != nil || kmh > 60. For a line that only chooses the colour of a number on a
screen, false would do.

## 2
verdict: fine
cue: number-edges
22 and 23 pass the first half, 0 to 4 pass the second, and 5 to 21 pass neither. So all
seven hours of the night cost more, and no other hour does.

It is quick to check when you do not argue about the operator but put numbers in. Four are
enough here, the ones on both sides of each limit: 21, 22, 4 and 5. If the clock of the
till could send 24 for midnight, the answer for it would still be right. If it counted
from 1 to 12, twice a day, the code would be broken.

## 3
verdict: broken
cue: bytes-not-characters
len counts bytes. José Ángel Fernández has 20 characters, and three of them take two
bytes, so len says 23. The name would fit, and it is printed in small letters. A Greek
name with 11 letters is small as well.

The limit is about what people see, so it has to be counted in runes:
utf8.RuneCountInString(name). Nothing crashes and nobody writes a ticket about it. The
guests with an accent in their names just get the worse ticket. If the limit were the size
of a field in an old file, bytes could be right.

## 4
verdict: fine
cue: discarded-error
The error is thrown away, and it does no harm here. For "ten" or an empty field Atoi
returns 0. For a number that is far too large it returns the largest int. Both lie outside
10 to 40, so every text that is no number gives false, which is the answer the cashier can
do something with.

It works because the range has two ends and 0 is outside. With only n <= 40, an empty
field would be a group. If the cashier had to know why, the error would be needed: "not a
number" helps more than "no group ticket".

## 5
verdict: depends
cue: zero-or-absent
Can somebody mean 0? If the staff write 0 to keep a cabin empty, for example because its
door is broken, then this lets 8 people in. If they take such a cabin off the rope and
nobody ever writes a 0, the code is right and short.

0 stands for "nothing was said" here, and it can also be a number that somebody chose. The
code cannot tell the two apart, and the text above does not say whether the second one
happens. Ask that before you change anything. If it does, the caller has to pass on
whether the setting was there, for example as a second result.

## 6
verdict: fine
cue: zero-or-absent
A silent sensor leaves Closed at false, its zero value. So a door that nobody has heard of
counts as open, and the cabin stays.

A broken sensor is not mentioned anywhere in the code, and that is what looks careless.
Put it in: front is {"front", true} and back is empty, so true && false is false. With two
broken sensors it is false as well.

The word "new" in the text matters. If the program kept the two values from the last stop,
a sensor that breaks on the way would leave an old true behind, and the cabin would leave
with a door that nobody has checked.

## 7
verdict: broken
cue: number-edges
A guest pays 0.80 with coins of 0.50, 0.20 and 0.10. The sum is 0.7999999999999999, so
Paid returns false and the gate stays closed. In another order, 0.10 first, the same three
coins do open it.

A float64 cannot hold 0.10 or 0.20 exactly. The error is tiny and does not matter for the
weight of a cabin. It matters as soon as a comparison asks for exactly this value, and
with money it always does. In whole cents, 50+20+10 >= 80, there is no error at all.

## 8
verdict: broken
cue: number-edges
No number is at least 18 and less than 6 at the same time, so this is false for all 24
hours and the lamps never go on.

Both halves are right when you read them alone, and the line reads like the sentence above
it. But the range goes over midnight and has two pieces, one before and one after, and an
hour is only ever in one of them: hour >= 18 || hour < 6. A single test with 20 would have
shown it. For lamps that are on from 6 to 18, hour >= 6 && hour < 18 is right.

## 9
verdict: broken
cue: zero-or-absent
A guard who was not heard leaves Blocked at false, its zero value. So "no report" and "I
looked, and it is free" are the same value, and the cable car starts when it knows
nothing.

false has two meanings here, and the code uses the harmless one. A field Free would be
false without a report, and then the start waits. If the ropes were checked by an
automatic switch that always answers, Blocked would be as good as Free. The bug is in the
name of a field, which is why it is easy to miss in the condition.

## 10
verdict: fine
cue: number-edges
The division drops the rest, and that is harmless here. A result of 79 stands for anything
from 79 up to just below 80, and that is less than 80 in any case. Rounding down can never
carry a value over a whole number from below. 28 of 35 is exactly 80, and 27 of 35 is 77.

The multiplication comes first, which matters: taken/places would be 0 for every cabin
that is not full. The two other alarms are quiet as well, because places is never 0 and
the numbers are small. With "more than 80%" it would be wrong: 29 of 36 is 80.6%, and 80 >
80 is false.
