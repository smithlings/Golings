07_maps/04_sorted_keys

Go changes the starting point of a map loop on purpose, so that nobody relies
on an order. A test that compares such a list with a fixed one passes on some
runs and fails on others. When a test fails only sometimes, look for a map
loop before you blame the test. Data in a fixed order makes both the program
and its tests repeatable.
