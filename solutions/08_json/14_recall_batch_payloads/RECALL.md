05_slices/03_append_aliasing

append makes a new array only when the old one is full. Whether two results
share memory therefore depends on the capacity of the slice, which you do not
see in the code. That is why such a bug can pass small tests. Here JSON hid it
further: the payloads were written out only after the loop, long after the
damage was done.
