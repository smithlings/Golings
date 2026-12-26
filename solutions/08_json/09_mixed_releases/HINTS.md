Hints for this exercise, from far to near. Take one at a time.

## Start from the shape of the data

Downloads is a stub. Write Go types for a release and an asset that mirror
the JSON, then decode into a slice of releases. A list of a type without a name is written
[]struct { ... }, and a field can have such a type too, with its tag behind the closing brace.

## Decode first, filter after

Decode the whole array before building any result, so malformed JSON or
a wrong type returns an error with nothing partial. Then loop over the
releases and their assets.

## Total per tag with two filters

Skip drafts, count only assets whose name ends in ".tar.gz", and add each
download count into a map under the release's tag.
