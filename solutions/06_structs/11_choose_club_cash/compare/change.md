Members now pay by card, and the money arrives some days later. Until then the entry is open.

- AddOpen(cents) writes an open entry and returns its number, as Add does.
- Arrived(number) says that the money is there. It returns false when the entry is not in the book or not
  open.
- Balance() returns only what has arrived, and Open() the sum of the open entries.
- Change and Remove work for both kinds. A member who pays too much by card gets a correction before
  the money arrives.
