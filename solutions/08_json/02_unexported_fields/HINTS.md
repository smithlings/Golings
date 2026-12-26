Hints for this exercise, from far to near. Take one at a time.

## Check the Session struct against the test JSON

Go through the fields one at a time and compare each with its key. Look
closely at how each field is spelled.

## encoding/json can only reach some fields

The package lives outside yours and works by reflection, so what it may
read and write depends on the field's name. The tag only chooses the key;
it does not grant access.

## Rename the field

Change the field's name so that it starts with a capital letter, and keep
the tag as it is. Nothing else needs to change.
