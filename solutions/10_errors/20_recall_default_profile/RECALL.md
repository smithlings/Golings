04_functions/04_pointers

A pointer is copied like any other argument. The caller and the function then have two
pointers to one value. Changing the value, with *p = or p.Theme =, is seen by both. Changing
the pointer, with p =, is seen by nobody else. The compiler accepts it, because assigning
to a parameter is allowed.
