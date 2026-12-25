# Hints

Ask for one hint at a time. The first is about the order of work, the others about one part each.

## Which piece comes first?
`friend` and `list` with one friend and one expense already need everything that connects the
parts: arguments, a file, output, an exit code. Build that thin piece first, and leave `settle`
for last. Keep `main` small: let one function do the work, return an error, and let `main` print
it to stderr and exit.

## Amounts and the file
Count in whole cents, so that nothing is rounded before `settle`. Check the form of an amount
before you turn it into a number: 12.5 has 50 cents after the dot, not 5. When you read the file,
"there is none" is a new journey. Every other problem is an error, because the next save would
write over what is there. When you save, write a second file and give it the name of the first one
with os.Rename at the end. Then a save that stops in the middle has not touched the list.

## settle, on paper
Work out for each friend how much more or less than an equal share they have spent. These numbers
add up to zero. Now let one who has spent too little pay one who has spent too much, the smaller
of the two amounts. Who is finished after that payment? Repeat until all are zero.

## The last cents
10.00 for three friends is 3.33 each, and one cent is left over. With 1.00 for seven, two cents
are left over. Give each of them to a different friend before anybody pays. If the numbers above
do not add up to zero, this is the reason.
