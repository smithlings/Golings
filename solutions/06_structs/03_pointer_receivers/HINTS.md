Hints for this exercise, from far to near. Take one at a time.

## Look at the receiver of Add

The method runs and appends, yet the test sees an empty cart. Check what
the receiver parameter holds when Add is called.

## The receiver is a copy

With a value receiver, Add changes its own copy of the Cart and throws
it away on return. The caller's Cart never sees the new item or the total.
Put a star in front of the type in the receiver, on Count too.

## Then read the compile error

It says that Cart does not implement Adder, because Add has a pointer
receiver. The method now belongs to the address of a cart, not to a cart. So
think about what Restore should hand to AddAll. The value receiver compiled
here, and the interface held a copy of the empty cart.
