Hints for this exercise, from far to near. Take one at a time.

## Run the test and read the error

CountLevels uses Unmarshal on the whole input. Think about what that call
expects to find in its data.

## Unmarshal reads one value, a Decoder reads many

Unmarshal wants exactly one JSON value, so several objects in a row make
it fail. A Decoder's Decode call reads the next value from the stream
each time.

## Loop on Decode until the input ends

Make a decoder from r and call Decode in a loop, counting each entry's
level. io.EOF means the stream ended cleanly, so return the counts;
any other error is returned as an error.
