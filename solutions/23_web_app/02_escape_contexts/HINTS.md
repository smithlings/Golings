Hints for this exercise, from far to near. Take one at a time.

## Look at the types of the view that Render builds

The template escapes what it is given. Render converts the strings of the user
into other types first, and those types tell html/template to skip its checks.

## The website is the easy one

Hand the template a plain string for the website, and it checks the scheme for
you. For the bio, a plain string is safe too, but the <br> is escaped with the
rest. Which part of the bio did you write, and which part did the user write?

## Two ways to keep them apart

Give the template the lines of the bio, and let the template write the <br>
between them. Or escape the text first with template.HTMLEscapeString, then put
in the <br>, and only then call it template.HTML. In the other order you would
trust the text of the user again.
