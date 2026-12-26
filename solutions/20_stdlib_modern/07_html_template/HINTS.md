Hints for this exercise, from far to near. Take one at a time.

## Look at the output for a script body
Run the test and compare the body it gets with what is expected.

## The two template packages share one API
text/template writes values as they are. html/template escapes each value for
the place it lands, including attributes and URLs.

## Change the import
Import html/template instead of text/template. No other change is needed, and
you must not escape by hand or use template.HTML.
