Hints for this exercise, from far to near. Take one at a time.

## Draw who holds what

Two places, three jobs of Ada, one of Bob. Draw for your version which goroutine holds a
place and what it waits for. Does anybody hold a place while waiting for something else?

## When may a job start?

Finish the sentence: a job may start when it is the first of its customer, and when ...
Only a job for which the first half is true should ask for the second.

## Jobs that wait need no goroutine

A function in a slice can wait too, and a slice keeps its order. Keep one queue for each
customer in a map. Who takes the next job out: the one who adds, or the one who has just
finished?

## The first and the last job of a customer

Add finds either a customer whose jobs are being worked on or a new one. Decide how it can
tell. When the last job is done, look into the queue and remove it without letting go of
the lock in between.
