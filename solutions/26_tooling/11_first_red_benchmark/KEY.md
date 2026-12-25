# Key

## a
cost: 5 minutes, plus a night
The next morning the job says 2.8 ms and is red. Your colleague puts the rounding back
in and starts to suspect the next commit.

## b
cost: 2 minutes
"Yes, the job has moved. The old build server broke down on Thursday morning, so it runs
on the other one now. I do not know what kind of processor that has. Go is the same
version, and I copied the settings of the job as they were."

## c
cost: 1 hour
A third of the time goes into looking up the price of the wood, a third into memory for
the parts of the frame, and 2% into the rounding. You have no profile from last week to
compare it with. You know now where the time goes, and not why there is more of it.

## d
cost: 15 minutes
In milliseconds. Ten runs of Wednesday's code, then ten of today's:

    Wednesday  1.9  1.9  3.4  3.6  3.1  1.9  2.0  2.8  3.3  1.9
    today      3.2  2.9  1.9  1.9  2.0  3.5  3.3  1.9  1.9  2.7

## e
cost: two days
On your own computer Quote now takes 1.5 ms where it took 1.9. The job is green for two
nights and red in the third, with 2.6 ms.

## cause 1
verdict: wrong
The date fits, and the author suspects his own work, which is honest. If a commit from
Thursday were to blame, the code from the day before would be fast on the same machine,
and the new code slow in every run. Do the two differ when nothing else does?

## cause 2
verdict: wrong
A new compiler can make a function slower. All runs would then be slower by about the
same share, with old code as well as new. That needs a new version on the day it began.
Which version did the job use before Thursday, and which one now?

## cause 3
verdict: right
The other build server belongs to three teams, and their builds run there day and night.
When one of them is busy, Quote has to share the processor, and the benchmark also
counts the time in which Quote has to wait. When nobody builds, it takes 1.9 ms as it
always did. Both versions of the code can do that.

Run a benchmark on a machine that has nothing else to do, several times with -count=10,
and compare the old and the new code on the same machine within the same hour. benchstat
does the comparing and says whether a difference is more than chance. A fixed limit in
milliseconds is only good for one machine. In real projects such a job is often switched
off after a month of red mornings, and then it misses the real slowdown.

## cause 4
verdict: wrong
A slower processor is a good guess when a program has moved. It would be slower all the
time, by about the same factor, and no run would come near the old 1.9 ms. How far apart
are the runs, and how fast is the fastest?

## order
moves: d
cue: weak-test
Old and new code, on the machine that is red, many times: only the code differs between the
two rows, and it makes no difference. That clears the commits. The runs jump between 1.9 and
3.6, and the fastest is as fast as ever. A slower processor or a slower compiler would have
made all of them slower. Something else takes the time, and only now and then.

Asking Priya first is a good start too. The message does not say what else happened that
day, and she knows it in two minutes. Her answer rules out Go and puts the machine on the
list, but it does not clear the commits, so the comparison has to follow all the same.

A profile is the right tool when you know that the code is slow and want to know where.
Here the first question is whether it is slow at all. Taking out one commit after the
other costs a night each, and with a number that jumps, one of them would have looked
guilty by chance.
