09_interfaces/06_nil_interface

An error is nil only when it holds neither a type nor a value. So a function
that returns error should not keep its result in a variable of a pointer type
and return that. Printing the error does not help you find this: fmt writes
<nil> for it, as if everything were fine. Compare with nil in a test of the
good case.
