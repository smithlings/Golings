Hints for this exercise, from far to near. Take one at a time.

## Look at what the caller's errors.Is is shown

The test only trusts errors.Is, not the message text. Read the two return
statements of Redeem with that in mind.

## errors.Is follows a chain of wrapped errors

An error ends up in that chain only if the code that built the outer error
put it there on purpose. Check, in each return, whether the sentinel is
linked or only mentioned.

## Wrap each sentinel and name the code

Both returns should build the error with fmt.Errorf, put the coupon code in
the text, and wrap the matching sentinel with the verb that keeps it in the
chain.
