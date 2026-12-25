Hints for this exercise, from far to near. Take one at a time.

## Where does Decode put what it reads?

Look at what the variable handed to Decode points to. A nil *Forecast gives
Decode nowhere to write, so it returns an error. Declare a value, and pass its
address.

## A float64 cannot say "nothing"

After decoding into a float64, a missing temperature and a real 0 look the
same. A pointer can be nil. Forecast must keep its fields, so where else can
such a type live?

## Decode into a type of your own

Declare a struct inside GetForecast that looks like the JSON, with a *float64
for the temperature. Check it for nil, and build the Forecast from it. For the
answer that is cut off, look at the verb that wraps the error of Decode.
