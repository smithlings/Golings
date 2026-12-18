The change is about turning a discount into data and back, and {b}'s
discounts are data already.

{b} is a kind and a number. Saving it is two struct tags. Loading it needs
one check, that the kind is one the package knows. Everything else is
what encoding/json does for any struct.

{a} has one type per discount, and a Cart holds an interface. json can
write each type, once it has a MarshalJSON method that says which kind it
is. It cannot read one back: it has no way to pick a type from the name in
the text. So Cart gets a loader of its own with a switch on the kind, next
to three methods that write the same kind names in the other direction.
The names now live in two places that must agree, and a fourth discount
has to be added to both. The interface was there to avoid a switch on the
kind, and saving a cart brings the switch back.

{a} is the better start when the change is a new kind of discount that
brings its own behaviour. Say a tiered one, where the price per unit drops
at 10 units and again at 50, with a table to match. {a} adds one type and
the rest of the package does not change. {b} has to give its two fields a
meaning for the new kind, or grow a third field that the other kinds
ignore, and Off grows another case.

Neither is wrong. An interface is easy to extend with new kinds. Plain
data is easy to store, copy and send. Ask which of the two the next change
is likely to need.
