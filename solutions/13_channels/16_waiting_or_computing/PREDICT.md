# Predict before you run

Read letters.go, then write your answer under each question and save. The runner does not run
the tests until every question has an answer. It keeps your first answers, so you can compare
them with ours at the end.

## 200 letters, 4 processors. About how long does the program take as it is, and how much of that time is each processor busy?

55 seconds. There are four goroutines, and each needs 1.1 seconds for a letter, so 200 letters are
50 rounds. Of each round, 1 second is waiting. A processor is busy for 5 of the 55 seconds.

## The archive allows 50 requests at the same time. Your colleague changes the 4 goroutines to 50. What gets better, and what gets worse?

The time gets better, because now 50 requests wait at the same time, and waiting needs no processor.

But the same 50 also read. The first 50 photos arrive together, and then 50 letters are being read
at the same time, with 200 MB for each. That is 10,000 MB, where 800 would do. It does not even
help, because four processors compute four letters at a time. The other 46 are begun and wait for
their turn.

We measured the second part with other work of this kind, 48 pieces that only compute, on an Intel
i5-6300U with 4 logical processors, Go 1.27.5, and other programs running next to it:

| goroutines | time | unfinished pieces at the same time |
| --- | --- | --- |
| 1 | 6.2 s | 1 |
| 2 | 3.2 s | 2 |
| 4 | 1.7 s | 4 |
| 8 | 1.7 s | 8 |
| 48 | 1.6 s | 48 |

At another time, 4 goroutines needed 2.3 s and 48 needed 2.6 s. More than four never helped much.

## So there are two numbers. Who decides each of them? What would you change on a computer with 16 processors?

For work that waits, the other side decides: how many requests does the archive allow, how many
connections does the database take? For work that computes, it is the number of goroutines that can
run in the same moment, runtime.GOMAXPROCS(0).

On 16 processors you change nothing. The program asks Go for the second number, and the first one is
the same as before, because the archive has not changed. If you had written a 4, or had taken one
number for both, you would have to think again on each computer.

The goroutines themselves are not what you have to save. Ours starts 200 of them, and
most of them wait. That costs about 2 KB each.

One thing our answer leaves open: 50 photos arrive each second and 40 are read, so finished photos
pile up in memory. For 200 small ones that is fine. For a million, the reading would have to
hold up the fetching.

Often it does not matter. If each piece computes for a millisecond and needs little memory, one
goroutine for each is fine. Look for the number when a piece holds something large, or when
somebody else has to bear it.

## Ready? Write yes below once your answers are final.
yes
