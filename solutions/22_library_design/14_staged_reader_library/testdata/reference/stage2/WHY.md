the loop moved from ReadFile into Read, and it now collects the bad lines instead of returning at the first one. The rules for one line became a function that knows neither the path nor the number.
