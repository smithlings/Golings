Hints for this exercise, from far to near. Take one at a time.

## Compare your output with what go doc would show

The test tells you why each wrong entry is wrong. At the moment missing only
checks one thing, whether a doc comment exists.

## Think of who can see the function and what counts as a comment

go doc leaves out names a user of the package cannot call, and that includes
methods on a type that is not exported. And a comment that holds only a
directive such as //go:noinline is not documentation. Comment.Text drops
directives.

## Make missing say all of it

Return false for a function whose name is unexported, and for a method whose
receiver type is unexported. Otherwise report it when there is no doc
comment, or when the comment's text is empty after trimming.
