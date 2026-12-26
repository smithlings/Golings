// I AM NOT DONE

// testdata/shop calls the deprecated money.Cents(cents, currency) 36 times;
// its replacement is Format(currency, cents). By hand that is slow and easy
// to get wrong, and text search and replace cannot swap arguments that are
// themselves expressions. Go's formatter can also rewrite code by a
// pattern, matching syntax rather than text:
//
//	PATTERN -> REPLACEMENT
//
// Both sides must be Go expressions. Single lowercase letters are
// wildcards: each matches any expression and carries it to the right-hand
// side. Add -l to list the files that would change before you add -w. The
// chapter README names the command.
//
// Done when: testdata/shop calls money.Format wherever it called
// money.Cents, with the arguments in Format's order, and package money no
// longer declares Cents.
package swaparguments
