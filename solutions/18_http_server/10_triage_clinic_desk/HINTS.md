Ask for one hint at a time. They say how to look, never which verdict is right.

## Ask who can send this
The text above each snippet says who reaches the handler. Think of the most
inconvenient request that this sender could make, and follow it line by line.

## Find the moment the handler returns
Work out what net/http does before the handler runs and after it has returned. Then
ask of each value whether it is still useful at the time it is used.

## Let two requests in
Put a finger on two lines and let a second request run between them. Who reads, who
writes, and what does the second one see?

## Say the types out loud
For each assignment and each method call, name the type on both sides. Is this the
original or a copy, a pointer or an interface?
