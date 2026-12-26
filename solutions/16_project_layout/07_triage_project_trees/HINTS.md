Ask for one hint at a time. They say how to look, never which verdict is right.

## Read the first line of each go.mod
It says which module the files below it belong to, and how every import path in that module
begins. The directories on the disk say neither.

## Draw an arrow for each import
Write down the packages and draw an arrow from each one to those it imports. Then follow the
arrows. Can you come back to where you started?

## Ask who can reach it
For each directory ask who can import it: this module, some others, or everybody. Compare
that with what the text says the people want.
