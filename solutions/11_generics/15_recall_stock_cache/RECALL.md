07_maps/06_map_of_structs

A struct that you read from a map is a copy. Changing the copy leaves the map alone, and
the change lasts only when you store the copy again. The compiler refuses
c.entries[key].changes++, but it says nothing once a variable stands in between.
