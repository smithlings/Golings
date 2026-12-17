07_maps/02_nil_map

Report collects errors in a map field, and its zero value is meant to be
usable. The map is nil until something makes it, so the first Add panics.
Add has to create the map the first time it is needed.
