07_maps/02_nil_map

A nil map can be read like an empty one, but it has no memory to write to.
That is why Err works on an empty Report and hides the problem until the first
Add. A type whose zero value should be ready to use has to make its maps
itself, at the first write.
