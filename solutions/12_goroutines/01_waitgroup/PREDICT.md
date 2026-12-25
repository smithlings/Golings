# Predict before you run

Read notify.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## NotifyAll is called with three users and a send that takes 20ms. How many emails have been sent when NotifyAll returns?

Normally none. A go statement only starts the goroutine and does not wait for
it. The loop is over after a few microseconds, and a send takes 20ms. The
exact moment depends on the machine and the scheduler, and it is possible that
not even one send has started.

## Is the program wrong if a quick test happens to see all three sent?

Yes. Nothing in the code makes NotifyAll wait, so the test was only lucky with
the timing. On a slower or busier machine the same test fails. Code is correct
only if it works for every possible timing.

## Ready? Write yes below once your answers are final.
yes
