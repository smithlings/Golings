Hints for this exercise, from far to near. Take one at a time.

## Compare the error text with the test's prefix

The test wants a message that starts with `load template "welcome":
` and ends with the cause. Look at what Load returns instead.

## errors.New builds a brand new error

The new error has a fixed text and knows nothing about the one from
ReadFile, so the cause is gone. Callers cannot find it with errors.Is.

## Wrap the original with fmt.Errorf

The %w verb keeps the original error inside the new one.

Use fmt.Errorf with a format that has the quoted name, a colon, and the
wrapping verb %w for err. The errors import is then unused, so replace
it with fmt.
