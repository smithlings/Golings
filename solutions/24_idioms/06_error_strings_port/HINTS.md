Hints for this exercise, from far to near. Take one at a time.

## Read each error string and each way an error is built

Two things are off. The strings do not read well when one is nested in
another, and errors.Is does not find the cause through the wrapping.

## The rules of the house style

Start in lower case, end without punctuation and skip "failed to". go doc
fmt.Errorf says which verb keeps the wrapped error findable, as opposed to
only copying its text.

## Rewrite each message and wrap with the right verb

Make ErrOutOfRange's text and every Errorf string follow the style, and keep
the context short, such as the thing being parsed. Wrap err and
ErrOutOfRange with the wrapping verb in all three places that add context.
