# Choose

Once your tests pass, the runner shows two versions of this app, A and B.
Both pass the same tests as yours and both answer the same requests. Read
them, then answer below. Start the first answer with A or B. There is no
right answer and no score: what you wrote first is kept, and the runner
shows it next to what happened.

## Next month the notes page gets a form: a good POST redirects to the new note and sets a cookie, a bad one shows the list again with a 422. Which do you change, A or B?

B

## Why? One sentence.

A redirect and a cookie are things net/http already does, so the handler can call them without teaching a page value about them.

## Which of these is yours closer to?

B

## Ready? Write yes below once your answers are final.
yes
