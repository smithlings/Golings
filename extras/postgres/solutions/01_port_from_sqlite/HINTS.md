Ask for one hint at a time. Each is closer to the answer than the one before.

## Start with the first message
Postgres found something in the statement that it cannot read. The table in the README has
the form of the placeholders. When that is right, the next message is about a type: compare what
the program sends for each column with the type of the column.

## What can the other desk do?
Add sends two statements, and between them the other desk can send one of its own. A
transaction does not change that, because the highest id is a question about the table and not
about your row. Can the statement that makes the row also tell you its id?

## The list is one value
As long as the SQL has one placeholder for each id, it looks different for every list, it breaks
for an empty one and it has a limit. Postgres knows arrays, and the README shows how to ask whether a
value is in one. In the same way, the parts need no commas: a []string is what the column holds.

## No parts
A nil slice and an empty one are nearly the same in Go. For Postgres one of them is NULL, and the
column does not take it.
