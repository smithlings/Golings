# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Two jobs may run at once. Ada adds three jobs, then Bob adds one, and each takes a second. Write down what should run in each second.

First second: Ada 1 and Bob. Second: Ada 2. Third: Ada 3. So three seconds, with one place
empty for two of them. That is right: there is nothing that could use it.

Such a small table is worth its two minutes. It is also the first test you can write.

## What is the smallest version that would be useful, and what does it leave out? Which parts have you built before?

Only the limit: a channel with room for as many jobs as may run (13_channels/04). It leaves
out the customers. Or only the customers: a queue for each in a map (07_maps/09), and a
goroutine that works through it. That one leaves out the limit.

Both are useful, and each is half of the answer. The difficulty is where they meet.

## Which test would your first complete version fail?

Two ideas are common, and neither passes.

Each job is a goroutine that takes a place and then waits for its customer's lock. With
Ada's three jobs, two of them hold both places. One runs and one waits, and Bob cannot
start although nothing would be in his way. The other order, first the lock and then the
place, frees Bob. But goroutines that wait do not queue in the order in which the jobs
were added, so the album may still be printed too early.

Or there are as many workers as places, and each customer belongs to one of them. Limit
and order are right, and it is short. But everybody who shares a worker with Ada waits for
her, while another worker has nothing to do. Large systems accept that on purpose.

What works is to let only the first job of a customer ask for a place. The others are not
goroutines yet, they are entries in a slice. One goroutine for each customer with work
does that. So does one place in the code that knows who is busy, and looks for the next
job whenever one is added or finished.

The end needs care too. A lane that finds its queue empty has to remove it before anybody
can add to it. Otherwise a job lands in a queue that nobody looks at any more.

## Ready? Write yes below once your answers are final.
yes
