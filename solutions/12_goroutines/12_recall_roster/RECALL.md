05_slices/04_copy_clone

A mutex protects data only while it is locked. Here the lock was correct and
still did not help, because the caller could reach the same memory after the
Unlock. A type that guards its data must not give away a slice, map or pointer
into it. It gives away a copy.
