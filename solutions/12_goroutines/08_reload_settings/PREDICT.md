# Predict

Read tariff.go, and answer before you run anything. A wrong guess is fine. Comparing it with
what happens is the lesson.

## The prices went from 2 and 20 euros to 5 and 50. How did the 30 euros come about, and how long was the car there?

15 hours. Fee read the old price for an hour, 2 euros, and then waited for the gate. In the
meantime the office changed both prices. So 15 times 2 is 30, and Fee compared that with the
new price for a day, which is 50. The old prices give 20 for this car, and the new ones 50.

Each number was right, and so was each read. They only did not belong together.

## Somebody proposes a mutex around both prices. How much longer does one Fee take then, and who would notice?

Measured with BenchmarkFee in tariff_test.go, on an Intel i5-6300U with Go 1.27.5. One Fee takes:

| goroutines at the same time | atomic.Pointer | sync.Mutex |
|---|---|---|
| 1, nobody else wants the lock | 1.9 ns | 19 ns |
| 2 | 1.0 ns | 23 ns |
| 4 | 0.6 ns | 41 ns |

With the pointer more goroutines get more done, so the time for one Fee falls. With the lock they
wait for each other, and it rises.

Nobody at a car park notices 40 billionths of a second. A mutex is fine there, and many
people find it easier to read. The pointer is worth it where many goroutines read the same
thing all the time, for example the settings that a busy server looks at for each request.

## Ready? Write yes below once your answers are final.
yes
