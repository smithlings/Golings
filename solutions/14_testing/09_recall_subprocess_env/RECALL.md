07_maps/04_sorted_keys

Env built its list by ranging over a map, so the entries came out in a
different order on each call. A test comparing the list with a fixed
expectation then passed or failed by chance, which is how this bug usually
shows up in a test suite. Sorting the keys first makes the list the same on
every call.
