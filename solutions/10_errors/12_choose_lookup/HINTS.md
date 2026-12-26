Hints for this exercise, from far to near. Take one at a time.

## Run the test for the switched-off service

Read what Find returned for it and compare with the error the test wants.

## Find has one check per way to fail

A name that is not in the map is one way to fail. A switched-off service is
another, and it has a field of its own on Service.

## The field is never looked at

After the lookup finds the service, nothing checks Enabled, so a service
that is switched off is returned like a good one. Return the matching error
there, written the way the unknown-name error is.
