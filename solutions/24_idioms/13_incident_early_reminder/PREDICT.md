# Predict before you run

Read the ticket in service.go, then service.log and the code. Write your answer under
each question and save. The runner does not run the tests until every question has
an answer. It keeps your first answers, so you can compare them with what the tests
show.

## The log is in UTC. What did the clocks at home show each time a phone rang? Write down the times that are not 09:00.

Hamburg: 08:00 on 26 October, and 10:00 on 29 March. New York: 10:00 on 8 March. All others are
09:00, the second one on 26 October too.

New York is five hours behind UTC in winter and four in summer, and its clocks went forward on
8 March. In Hamburg it is one hour ahead in winter and two in summer. The log looks calm on the
bad days and seems to jump on the day after. At home it is the other way round.

## What is the cause, and which earlier chapter does it come from?

next takes nine o'clock today and adds 24 * time.Hour. A Duration is an amount of time
(20_stdlib_modern/02), and a day is not always the same amount. When the clocks go
forward it has 23 hours, so 24 hours after nine it is ten. When they go back it has 25, and
the phone rings at eight. Then next is asked again, finds that nine is still to come today,
and the phone rings a second time. For a tablet, that is the worse day of the two.

On Monday all is well again, because next starts from nine o'clock on the new day. That
is why nobody sees it for half a year.

## Which clue points somewhere else, and what speaks against it?

The move to the data centre, five days before the ticket. But the phone rang at a wrong time
in October too, when the service was still in the office, and in New York on 8 March. And next
never looks at the zone of the server: it uses the one of the customer.

The customer in New York has not complained. That says something about the customer, not
about the program.

## Ready? Write yes below once your answers are final.
yes
