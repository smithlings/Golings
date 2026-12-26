# Key

## a
cost: 10 minutes
Mia wrote to the office on Thursday. These are her requests from that evening, with the
machine that answered and the start of the session ID that came with each request:

    19:02:10 web1 POST /login     303 new session 7QK2
    19:02:11 web1 GET  /lessons   200 session 7QK2
    19:09:40 web1 GET  /lessons/4 200 session 7QK2
    19:21:05 web2 GET  /lessons/5 401 session 7QK2
    19:21:09 web1 GET  /lessons/4 200 session 7QK2

At 19:21:09 she had pressed the back button.

## b
cost: a day
On the day with the long sessions 49 pupils write to the office. On the day before it
was 52. You put the old value back.

## c
cost: 2 minutes
Two things happened on that Tuesday. For more security, a session now ends after 30
minutes without a click. Before, it was 12 hours. And because the site had become slow
in the evening, the program now also runs on a new machine, web2. It gets a request
whenever web1 is busy.

## d
cost: a week
The complaints go on as before. The library also keeps its sessions in memory, unless
you tell it something else.

## e
cost: 30 minutes
Until that Tuesday there were about 600 sign-ins a day, since then there are about
1,500. The line goes up in the evening with the number of pupils, and down at night. No
single hour stands out.

## cause 1
verdict: wrong
A good suspect. Pupils watch a long lesson without a click, and most lessons are watched
in the evening. The session would then be over for good, and it would always end after a
pause that is longer than the limit. Which check shows how long the pause was, and
whether the same session works again later?

## cause 2
verdict: wrong
A restart does empty a table in memory, and nobody would see it as a release. But the
table belongs to everybody. All pupils who are signed in would be thrown out in the same
moment, and would sign in again within a few minutes. Which check would show that?

## cause 3
verdict: right
web1 made the session and wrote it into its own table. web2 has never heard of it and
answers 401, although the pupil did nothing wrong. Four seconds later web1 still knows
her. When she signs in on web2, the same thing happens the other way round.

The table has to be in a place that both copies can reach, such as the database. Sending
each pupil to the same machine every time hides the problem until that machine restarts.
In real systems nobody tells you about the second copy, because it was started
automatically. The names in the log are then long and look alike.

## cause 4
verdict: wrong
A browser leaves a cookie out when its path, its domain or its SameSite rule does not fit
the request. That depends on the address and on where the click came from, so the same
click from the same page would fail every time. Which check shows what the browser sent
with a request that failed?

## order
moves: a
cue: state-in-one-process
One pupil's requests, one after the other, settle all four causes. Each request came with the
session ID, so the browser did not leave the cookie out. web1 still knew the ID after the
failure, so the session was not over and the table of web1 was not empty. Only web2 did not
know it. Ten minutes, and the log names both machines.

Asking what changed on that Tuesday is a good start too. It costs two minutes, because
something that starts on a certain day has a reason on that day. The answer leaves two
suspects, the shorter limit and the new machine, so the log has to follow all the same.

Somebody who has run websites for years would name one suspect first: state that one
process keeps for itself. It works until there are two of them. That is a good reason to
ask how many there are, and not yet a reason to change anything.

A longer limit costs a day and tests only one idea. The code reads "not in my table" as "not
signed in". That was the same thing for as long as there was one table.
