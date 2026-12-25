Ask for one hint at a time. The first two are for stage 1, the third is for stage 2, and the last one is for stage 3.

## Stage 1: start with the steps
Open the file, go through its lines, split each line, check the parts. Write that down in
this order, in one function if you like. Count the lines from the start, also the empty
ones, because people count them in an editor.

## Stage 1: what an error needs
Somebody with thirty files needs the path and the line. The error from os.Open has the path
already. %w keeps an error inside another one, so that errors.Is still finds it. A
bufio.Scanner also stops when reading fails, and Scan says false both times. Err tells you
which it was.

## Stage 2: who knows what?
Go through your loop and ask of each line whether it needs a file, or only something to read
from. The path is known in one place only, and that place can add it to an error that comes
from below. Look also at the end: a BadLines with nothing in it is still not nil once it is
returned as an error.

## Stage 3: a line that breaks off
A Scanner hands out the text before an error as if it were the last line. ReadString of a
bufio.Reader gives you the text and the error together, so you can tell the two apart. At
the end of a file the error is io.EOF, and there the last line may be a good one.
