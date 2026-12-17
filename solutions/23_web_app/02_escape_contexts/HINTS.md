Hints for this exercise, from far to near. Take one at a time.

## Look at the types of the view that Render builds

The template is fine. Render converts the user's strings into other types
before the template sees them, and the test's hostile profile gets through
because of that.

## Some types tell html/template to skip its checks

template.URL and template.HTML are promises that a value is already safe.
Those promises are only sound for text you wrote yourself, never for what a
user typed.

## Hand the template plain strings

Pass the Profile itself, or strings, so the template escapes each value for
where it lands. The field names the template uses stay the same.
