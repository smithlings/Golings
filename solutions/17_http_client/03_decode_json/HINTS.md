Hints for this exercise, from far to near. Take one at a time.

## Where does Decode put what it reads?
The code compiles, but the test fails or errors. Look at what the variable
handed to Decode points to.

## Decode writes through its argument
Decode needs somewhere to store the result. A nil *Forecast gives it nowhere,
so it returns an error instead.

## Declare a value and pass its address
Declare f as a Forecast value, not a pointer, and pass &f to Decode. Then the
final return no longer needs a dereference.
