01_basics/06_conversions

Go never converts implicitly, and a conversion wraps the value it is given,
not the expression it appears to cover. float64(passed / total * 100) divides
two ints first, so every fraction is gone before the conversion runs.
Converting the operands makes the division a float division.
