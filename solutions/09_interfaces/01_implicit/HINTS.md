Hints for this exercise, from far to near. Take one at a time.

## Read the compiler error

It says *SMSNotifier does not satisfy Notifier and usually shows what is
wrong with the method. Compare the two Notify signatures.

## Every part of the signature must match

The interface method returns an error, and the SMS method returns nothing. A
method with a different signature does not count, even with the same name
and arguments.

## Return an error from SMSNotifier.Notify

Change its signature to return an error, return nil after a successful send,
and in the too-long case return an error saying so instead of a bare return.
