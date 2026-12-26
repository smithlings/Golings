Ask for one hint at a time. They say how to look, never which verdict is right.

## Name what is inside
For every interface in a snippet, say which concrete type is in it at that moment,
and whether it is a value, a pointer or nothing at all. The place where a concrete
type turns into an interface is worth a second look.

## Follow the copy
Assertions, receivers and parameters hand out copies. Ask what the copy still
shares with the original, and who else is going to write to that.

## Finish the sentence "or an error"
For each way a loop or a function can end, say what the caller gets. Then ask
whether two different endings look the same from outside.
