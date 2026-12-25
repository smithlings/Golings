Hints for this exercise, from far to near. Take one at a time.

## Three cases for each variable

Nobody has set it, it is set to a good text, or it is set to a bad one. Write down for each
of the three variables what Load does in each case. Only one of the cases uses the default,
and the second result of lookup tells you which case it is. An empty text is a bad one.

## A mistake does not end Load

After a mistake there are other variables to look at. Keep the mistake and go on. The errors
package can make one error of several, as in 10_errors/07. A message helps most when it has
the name of the variable, the text that was there, and what you want instead.

## The alarm

An Alarm needs a field to keep what NewAlarm was given. Its methods then have the numbers
ready and convert nothing. When you are done, config.go does not import os any more.
