Hints for this exercise, from far to near. Take one at a time.

## Look at the channel and how many sends there are

There is one send per mirror and a single receive. Compare the channel's
capacity with the number of senders.

## A send finishes without a receiver only if the buffer has room

On a buffered channel, a send blocks only when the buffer is full. Give
every sender a place to put its reply and none of them needs to be read.

## Size the buffer to the number of mirrors

The change is in make: give the channel a capacity equal to how many
senders there will be. The rest of Fastest stays as it is.
