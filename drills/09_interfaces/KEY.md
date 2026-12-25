# Key

## 1
verdict: fine
cue: typed-nil
A *Fault is returned as an error, but only after the check that it is not nil. The check
looks at the pointer itself, because fault has the type *Fault. If nothing is wrong, the
last line returns a plain nil, and the caller sees a real nil.

This is the safe way to go from a pointer type to an error. The short form, `return
test("brake")`, would save three lines and be wrong. In real code somebody shortens it
one day because a tool or a colleague suggests it. A test that calls Check with a `test`
that finds no fault, and compares the result with nil, finds that at once.

## 2
verdict: broken
cue: zero-or-absent
A map gives 0 for a night that is not in it, and it gives 0 for a night with 0 degrees
too. In spring that is the number people are looking for. They read "not measured" and
plant their tomatoes.

The check is a habit from numbers that are never 0, such as a price or a weight. Before
you use 0 as a sign for "nothing", ask whether a real 0 can turn up. If it can, use the
second result: `degrees, ok := lowest[date]`, and look at ok. A test with 5 and with -3
degrees passes. In real code it hits the customer with no points left or the team with
no goals, and they are treated as if they did not exist.

## 3
verdict: fine
cue: typed-nil
There is no interface in the way. fault returns a *Fault, f is a *Fault, and the
comparison asks whether that pointer is nil. For a lift without a fault it is.

*Fault has an Error method, and a function that returns it instead of error is a good
reason to look twice. Here := takes the type from the function, so f is a plain pointer.
In real code an exported method like this should return error, and a small one inside
the package may stay as it is.

## 4
verdict: depends
cue: typed-nil
The open fact: is the result of SelfTest declared as error or as *Fault? The
documentation fits both. With error, a lift in order gives a true nil, and only the
broken ones are stopped. With *Fault, the assignment puts a nil pointer into err, err is
not nil, and every lift is stopped, also the ones without a fault.

`go doc` shows the first line of the function, and that answers it. In real code the
variable is usually declared further up because several calls share it.

## 5
verdict: broken
cue: handed-out-state
Member returns a pointer into the club's own list. Badge means to change its own m, and
it changes the member. After the first badge the website shows that name in capitals
too.

The loop with the index is written with care, because a pointer to a copy would be
useless for changing a member. The question is whether callers should be able to change
one at all. If not, return a Member and a bool. A copy of this struct is cheap, and
m.Name can then be changed without harm. Badge should not write to m either: put the
capitals into a variable. In real code the pointer is often there only so that nil can
mean "not found".

## 6
verdict: broken
cue: typed-nil
The lift never starts. When both conditions are false, fault is a nil pointer, and the
return puts it into an error. The error that comes out knows its type, *Fault, so the
caller's `err != nil` is true.

A name for the result at the top and one return at the bottom is a tidy style in many
languages. In Go, declare the variable as `var fault error`, and it works. Or return
each fault where you find it, and write `return nil` at the end. In real code a printed
message gives a strange <nil>, or the program panics inside the Error method.
