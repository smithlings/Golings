Hints for this exercise, from far to near. Take one at a time.

## Look at the receiver of String

The test prints a plain IPv4 value, not a pointer. Think about which type
the String method belongs to.

## Pointer methods are not in the value's method set

Method String is defined on *IPv4 only. When fmt is given an IPv4 value,
it does not see a Stringer, so it prints the array the default way.

## Give String a value receiver

Drop the star in the receiver so the method belongs to IPv4 itself. The
body can stay as it is.
