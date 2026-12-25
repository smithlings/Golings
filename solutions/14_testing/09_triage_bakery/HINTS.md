Ask for one hint at a time. They say how to look, never which verdict is right.

## Put the bug back
Write down what the function returned while it had the bug, for the exact input in
the test. Then go through the test with that value, line by line.

## Look for the line that can fail
Find each place where the test can go red. For each one, ask what has to happen
before the program gets there.

## Ask where the expected value comes from
It can be written by hand, worked out by the same code, or be a second name for the
result. Say which it is before you trust a comparison.
