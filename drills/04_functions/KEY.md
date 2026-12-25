# Key

## 1
verdict: broken
cue: captured-variable
The loop says `i = range`, not `i := range`. There is one i for the whole function, and
it stands above the loop. Every closure looks at that same variable when it is called,
and by then the loop is over. All announcements name the last song.

One missing colon is easy to overlook, and the compiler accepts both forms. Delete `var
i int` and write `:=`, and each function keeps its own number. In real code the variable
often stands above the loop because somebody needed it after the loop too.

## 2
verdict: fine
cue: bytes-not-characters
A position in a string and a cut are a reason to think of letters with an accent. Here
both sides count the same thing. strings.Index gives the number of bytes before the
dash, and line[:i] keeps that many bytes. It does not matter that the é takes two of
them.

The cut can never go through a letter either, because it stands right before a space.
The mistake needs two different units: a number of letters that somebody has chosen,
used as a number of bytes. So ask where the number comes from. If it was found in the
same string, it fits. In real code strings.Cut does all of this in one line, and that is
a matter of taste.

## 3
verdict: broken
cue: number-edges
The middle of two such numbers always fits into an int16, but their sum does not. 20,000
and 20,000 make 40,000, and in an int16 that becomes -25,536. Go does not report it.
Half of that is -12,768, and the listener hears a loud crack in place of the music.

The division comes one step too late. sum gets its type from the two parameters, and the
line does not say so. Write `sum := int(ending) + int(beginning)`, divide, and turn the
result back into an int16. A test with quiet songs passes. In real code the same thing
happens with an int32 that adds up cents or bytes, and it takes a good month to show.

## 4
verdict: fine
cue: captured-variable
The deferred function is written down when played is still 0. It does not copy the
value. It reads the variable later, when Show returns. By then played has its last
value, on the early return too.

That is what the log needs, because the number is only known at the end. Without the
func() around it, `defer log(fmt.Sprintf(...))` would work out the text at once, and the
log would say 0 every time. In real code this form is used to log how long something
took or how it ended.

## 5
verdict: broken
cue: defer-in-loop
defer waits for the end of the function, not for the end of the round. After four guests
all four lines are still taken. The call to the fifth waits for a free line, and nobody
will hang up, because that happens only after the last guest. The show is silent.

Hanging up with defer is right, since talk may panic. It only has to belong to one
guest. Move the three lines into a function of their own, and call that in the loop:
then each defer runs when its guest is done. With four guests or fewer nothing goes
wrong, so a short test passes. In real code the lines are open files, or connections to
a database.

## 6
verdict: broken
cue: captured-variable
Both functions use the same variable, the parameter perSecond. The line in the middle
doubles it, and weekday sees that too, although it was written before. A spot on a
Tuesday costs the weekend price.

Reading from top to bottom suggests that weekday was finished before the price changed.
weekday looks at perSecond only when somebody asks for a price. Leave the parameter
alone and let weekend multiply by 2, or put the new price into a variable of its own. In
real code the variable is often called opts or path and is reused a few lines further
down.

## 7
verdict: fine
cue: defer-in-loop
A defer in a loop makes people nervous, because nothing happens at the end of a round.
All the calls wait until Broadcast returns. That is the moment the station wants: the
show runs after the loop and needs every room.

The early return is right too. If the third room is taken, the defers of the first two
have been set up already, and they run. The third has none, and there is nothing to give
back. There are never more than three rooms, once a year. In real code a function that
locks a few files together looks like this.

## 8
verdict: depends
cue: number-edges
The fact that flips it is whether a song can be in the list before anybody has voted for
it. Then len(votes) is 0, the division panics, and the whole page is lost with it. If
songs get into the list through votes, there is always at least one, and the function is
right as it stands.

The text says where the stars come from. It does not say how a song gets into the list.
Dividing whole numbers cuts off the rest, and that is what the station asked for, so
this part is no mistake. In real code, ask the person who fills the list. If nobody
can tell, a check for an empty list costs three lines, and you still have to decide what
the page shows for such a song.
