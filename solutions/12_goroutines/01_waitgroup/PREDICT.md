# Predict before you run

Read notify.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## NotifyAll is called with three users and a send that takes 20ms. How many emails have been sent when NotifyAll returns?

Almost certainly none. go send(user) only schedules the goroutines; the
loop finishes in microseconds and NotifyAll returns long before any 20ms
send completes. Nothing guarantees even one has started.

## Is the program wrong if a quick test happens to see all three sent?

Yes. With no wait, the result depends on scheduling. A passing run proves
nothing; the race detector and slower sends expose it.

## Ready? Write yes below once your answers are final.
yes
