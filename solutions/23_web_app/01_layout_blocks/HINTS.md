Hints for this exercise, from far to near. Take one at a time.

## Read parsePages and ask what each Parse changes

Every page starts from the same base template. Follow what the call that
adds a page's definitions does to base, and what it returns.

## A template value is a set, and Parse adds to it

Define the same name twice in one set and the later body replaces the
earlier one. The set you hand to a page must not be one that another page
also writes into.

## Give each page its own copy of the layout

Clone the base set before parsing a page into it, so each page adds its
definitions to a private copy. Clone returns an error as well as the new
set, which template.Must can handle.
