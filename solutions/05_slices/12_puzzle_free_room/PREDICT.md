# Predict before you run

This one has no trick in Go. The work is in the question. Write your answer under each
question and save. The runner does not run the tests until every question has an
answer. It keeps your first answers, so you can compare them with ours at the end.

## Draw a day with four bookings that is as unpleasant as the header allows. When is the room free?

Open from 9:00 to 18:00, booked 13:00 to 17:00, 14:00 to 15:00, 8:00 to 10:00, 10:00 to 11:00. The room is
free from 11:00 to 13:00 and from 17:00 to 18:00. It is not free at 15:00, although a booking ends there and the next
one that begins later does not exist. It is not free at 10:00 either, not even for a moment.

## What is your first idea, and which of your bookings breaks it?

Sort by the beginning, and look at the gap between each booking and the next one. The lesson from 14:00 to 15:00
breaks it: after it comes nothing, so 15:00 to 18:00 looks free, in the middle of the long afternoon.

Sorting by the end does not help. Then the long one comes last, and its beginning lies before the end of the
one in front of it, and 13:00 to 14:00 looks free.

## What do you need to know when you reach the next booking?

Only one thing: the time from which on the room is not booked by anything that I have seen so far. That is the largest
end up to now, not the end of the last booking. A booking can move it to the right, and never back.

With this sentence the rest follows. It starts at open. A gap is what lies between it and the next beginning. The
last gap ends at closing.

## Ready? Write yes below once your answers are final.

yes
