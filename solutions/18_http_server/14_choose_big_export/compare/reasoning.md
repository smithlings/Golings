The change is about size, and {b} never knew how large the file was. It holds one
booking at a time, so 3,000 and 2 million are the same to it. Its whole change is
the new column.

{a} had to give up the idea that the file is in memory. It writes to a temporary
file now, which it has to rewind, close and remove, and which needs room on the
disk. In return it keeps what it was built for: until the last booking has been
read, nothing has been sent, so it can still answer with a 500 and a sentence that
helps.

Measured with Go 1.27 on a laptop, the memory that is held while the bookings are
read (without the new column, so a file of 62 MB for 2 million):

    bookings     {a}       {b}
      50,000      2 MB     under 0.1 MB
    2 million    67 MB     under 0.1 MB

While its buffer grows, {a} needs the old and the new one for a moment, so the
real peak is higher. And it needs all of that again for each download at the same time.

For one campsite the table says something else. 3,000 bookings are 100 KB, and nobody will
ever notice them. There {a} is the better program: its failure is an ordinary error
page, its answer has a length, so the browser can show how far it is, and the
connection to the database is free again before a slow visitor has loaded the
file. {b} keeps the query open for as long as the download takes, and its only way
to report an error is to hang up.

So another change would have gone the other way: "if it fails, say why and when to
try again", or a first line with the sum of all bookings. {b} would have to know
the end before it sends the beginning.

Ask how large the answer can get, and what the visitor should see when it fails
half way. Which design is right follows from those two.
