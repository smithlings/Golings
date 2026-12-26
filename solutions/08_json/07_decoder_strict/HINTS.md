Hints for this exercise, from far to near. Take one at a time.

## Look at how Load reads and decodes

It reads everything and calls Unmarshal. Check whether that gives you
any way to react to a key the struct does not have.

## Unmarshal has no options

By default the decoder skips keys with no matching field, which is why
the misspelt key goes through. A json.Decoder, made from the reader,
has settings that Unmarshal lacks.

## Build a Decoder and switch on strictness

Create a decoder from r, call DisallowUnknownFields on it, and call Decode into the
Config. The ReadAll step is no longer needed. Then call Decode once more, into a
variable of type any: when nothing follows the object, its error is io.EOF. Every other
result, also no error at all, means that something is there.
