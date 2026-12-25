Hints for this exercise, from far to near. Take one at a time.

## Count what is in utils

It holds two unrelated jobs: slugs for addresses, and reading times. Each should
become a package named for what it does. The third function serves both.

## The package name becomes part of the call

Say the call out loud. If the package is called slug, then slug.Slugify says it
twice, and slug.Make is enough. Do the same for the reading time.

## Where should Words go?

No place is wrong, but they differ on the day when somebody changes Words, for
example to keep "don't" in one piece. If it belongs to the reading time, a
better estimate also changes the addresses of posts that are online. If it
belongs to the slugs, a new rule for addresses only moves an estimate a little.

## Move the code

Create the two directories under internal and move each function with whatever
it needs, such as the words-per-minute constant. One of the two packages imports
the other for Words. Delete utils, then change the imports and calls in main.go.
