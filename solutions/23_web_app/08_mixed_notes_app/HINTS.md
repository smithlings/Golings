Hints for this exercise, from far to near. Take one at a time.

## Name the failing test and ask which layer made that output

One test fails, and it is about how a note's text reaches the page. The
title comes out fine, so compare the body with the title and see which
template line and which Go function each one goes through.

## Something on the body's path tells the template to trust it

The title is escaped by html/template like any value, but the body is handed
to a helper in render.go that builds markup itself. What the helper returns
is written out as it is, so what goes into it matters.

## Escape the text inside the helper, and nowhere else

paragraphs must treat each piece of the body as plain text before it adds
its own tags. Escape the paragraph text first, then add the line breaks and
the p tags. Leave the templates and the handlers alone.
