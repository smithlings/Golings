Hints for this exercise, from far to near. Take one at a time.

## Do not split lines yourself

Jonas has a semicolon in his name, and his note goes over two lines. A program that splits
at every line break and every semicolon gets both wrong. encoding/csv knows the rules, and
its Reader has a field for the separator.

## The first column has a strange name

If Number is not found, print the first line with %q. The file starts with three bytes that no
editor shows, EF BB BF, the byte order mark. They say that the text is UTF-8, and in Go they
are "\ufeff". They belong to the file and not to the first column, so take them away before the
csv.Reader sees them. A bufio.Reader can look ahead with Peek.

## Which line was that?

Counting rows goes wrong after a note with a line break, and after an empty line. The
csv.Reader has counted already: see FieldPos for a row that was read, and ParseError for
one that was not. For wrong quotes a ParseError has two lines, the one on which the row
started and the one on which the Reader gave up. A row that was read ends where its last field
ends, and that field may have line breaks in it.

## Two kinds of error from the same method

The Reader returns an error for a row it cannot read, and the next call goes on with the
line after the one on which it gave up. With a quote that is never closed, that is the end.
It also returns the error of r, and then there is no next row. Use the type to tell them
apart. What does your loop do if it treats the second kind like the first?
