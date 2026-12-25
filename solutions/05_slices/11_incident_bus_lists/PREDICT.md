# Predict before you run

Read the ticket in trip.go, then office.txt and the code. Write your answer under
each question and save. The runner does not run the tests until every question has
an answer. It keeps your first answers, so you can compare them with what the tests
show.

## What is the cause, and which earlier exercise does it come from?

All the lists are windows on one array, that of the bookings. This is append aliasing from
05_slices/03. The list of bus 1 has 45 names, and behind them the array goes on with the
first name of bus 2. append finds room there and writes Lind over Novak.

That explains the hotel as well. The bookings are the same array, so number 46 is Lind there too.

## In which file and line does it begin?

In trip.go, in Split, where List is bookings[start:end]. Join in changes.go does the writing, and
it looks like any other append. Leave writes into the shared array as well: slices.Delete moves
the names behind the gap one place forward, and the bookings lose somebody without any sign.

## Which clue points somewhere else, and what speaks against it?

The two bookings of Mr Lind. Both were cancelled before the buses were filled, and at 18:04 no name
was there twice. Join also refuses a name that is on a list already. And a second booking would make a
list longer. Here a name was replaced, which is why the numbers are right.

## Ready? Write yes below once your answers are final.

yes
