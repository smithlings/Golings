The change is about tags only, and that favours the version that never tied
tags to IDs.

{a} has one function per list, so the change is one function: trim, lower
the key, skip empty ones. The ID function is not even opened.

{b} shares one loop between both lists, and the new rule is about strings:
trimming, lower-casing and skipping empty values cannot be written inside
a function that only knows that its values are comparable. The shared loop
has to learn about keys, IDs then pass an identity function they do not
need, and tags need a separate pass in front for the empty ones. Both
lists now run through a helper that was shaped by one of them. Making the
loop generic joined two things that only looked the same.

{b} is the better start when the change is about the loop itself. Say a
list must keep the last repeat instead of the first, or stop after 10
entries: {b} changes one place and both lists follow, while {a} needs the
same edit twice, and it is easy to do it once.

Neither is wrong. A type parameter removes a copy, and a copy that has to
change on its own is cheaper than a helper that has to serve two masters.
Ask whether the next change will treat the two lists alike.
