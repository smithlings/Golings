The change is "others add formats", and {b} is already shaped as a table of
formats.

In {b} a format is a value that sits in a map. Register is the map's missing
write path: six lines, plus a small adapter so a plain function can be an
Encoder. Write does not change, and the three built-in formats are not
touched.

{a} decides in Write, with a switch, and a switch can only be extended by
editing it. To let other packages in, the switch has to become a table, and
that table is what {b} already has. The final {a} is {b} without the
interface, which is fine for this: it shows that the thing that mattered
was the lookup, not the type. The edit rewrites the heart of the package
where {b}'s edit adds to its edge.

{a} is the better start when the formats are a closed list that only this
package knows. Say the formats are three, nobody outside will add one, and
the next request is a fourth built-in: a case and a function in {a}, with
nothing to register and nothing to forget.

Neither is wrong. A switch is the simplest thing that works for a closed
set, and a table is the simplest thing that works for an open one. Ask who
will add the next format.
