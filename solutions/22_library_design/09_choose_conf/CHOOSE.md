# Choose

Once your tests pass, the runner shows two versions of this package, A and
B. Both pass the same tests as yours and both export ErrSyntax and
ErrDuplicate. Read them, then answer below. Start the first answer with A
or B. There is no right answer and no score: what you wrote first is kept,
and the runner shows it next to what happened.

## Next month an editor plugin starts calling Parse to underline bad lines, and it needs each error's line number and the text of the line. Which do you change, A or B?

B

## Why? One sentence.

It already has an error type with a Line field, so I add one field instead of making callers parse the message.

## Which of these is yours closer to?

A

## Ready? Write yes below once your answers are final.
yes
