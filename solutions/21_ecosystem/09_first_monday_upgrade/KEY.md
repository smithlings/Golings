# Key

## a
cost: 15 minutes
Four things are new in 1.4.0. Pictures can be turned, tables can have a grey line between two
rows, and a page can have a number. A date can be printed in more languages. The list says
nothing about anything that got lost or works differently.

## b
cost: 2 minutes
Green, ten times out of ten. The code and go.mod are from Friday, the clock says Monday, and
the message does not come.

## c
cost: 1 minute
Two lines are different:

    -   example.org/date v1.2.0
    +   example.org/date v1.3.0
    -   example.org/pdf v1.3.0
    +   example.org/pdf v1.4.0

`go get` had also told Ida, in two lines that begin with "go: upgraded".

## d
cost: 1 minute
The command says "downgraded example.org/pdf v1.4.0 => v1.3.0". The test is still red, with
the same message.

## e
cost: a day
pdf has 9,000 lines. It draws, and it changes nothing outside its own values. The code of the
reminders has 40 lines. It calls date.AddMonths(day, 1) and sends the mail on that day. At
five in the afternoon you know both quite well.

## cause 1
verdict: wrong
A package can do that. It could set the time zone of the whole program, for example, and
then code that never calls it would behave differently. In that case, the old pdf would make
the test green again. Which check tries that?

## cause 2
verdict: right
The new pdf asks for date 1.3.0. The reminders use date as well, and Go takes one version of
it for the whole program, the highest that anybody asks for. In date 1.3.0, a month after 31
January is no longer the last day of February. It counts on into March, as AddDate in the
package time does. So the reminder would come three days late.

Going back to the old pdf does not help. date has a line of its own in go.mod, and there it
stays at 1.3.0. Take the whole go.mod from Friday if you need peace today. Then read what is
new in date 1.3.0, and choose the day in your own code. `go mod graph` shows who asks for
which version. In real projects, an upgrade of one package often brings ten others along.

## cause 3
verdict: wrong
It fits, because on Friday it was green and on Monday it is red. A test that asks for
today's date does behave like this. The message speaks of 31 January and 28 February, though,
and these are fixed in the test. Which check runs the old code on the new day?

## cause 4
verdict: wrong
Then the test would have been red on Friday as well, because it is the same test with the
same day in January. Nobody has touched either of them. It is true that the code relies on
something that it never says, namely what a month after 31 January is. Which check shows what
is different since Friday?

## order
moves: c, d
cue: breaking-change
Ida says that pdf is the only thing she has changed, and go.mod says something else. That
costs one minute and is the best first move. Now two packages are new, pdf and date. The
old pdf tells them apart: the test stays red without the new one, so it is date. The other two
causes need no check. The message names both days, so today's date plays no part, and the
same test was green on Friday.

Without the look at go.mod, the old pdf leads you astray. The test stays red, pdf seems to be
innocent, nothing else is new, as far as you know, and you start to look in your own code.
Friday's commit is a good check too. It is green, so one of the new versions is to blame, but it
does not say which one.

And 3 March must not go into the test. The test is there to say this. It has told Ida on a
Monday morning what the parents would have told her in March.
