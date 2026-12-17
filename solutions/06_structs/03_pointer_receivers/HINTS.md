Hints for this exercise, from far to near. Take one at a time.

## Look at the receiver of Add

The method runs and appends, yet the test sees an empty cart. Check what
the receiver parameter holds when Add is called.

## The receiver is a copy

With a value receiver, Add changes its own copy of the Cart and throws
it away on return. The caller's Cart never sees the new item or the total.

## Use a pointer receiver, on both methods

Put a star in front of the type in the receiver of Add so it works on
the caller's Cart. Count should follow the same convention, so give it
a pointer receiver too.
