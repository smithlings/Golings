07_maps/08_clone_overrides

A map variable is a reference, so cfg := defaults is not a copy. Layering
overrides onto it wrote through to the package's defaults, and each call
inherited what the previous one left behind. Cloning the defaults first
keeps every call independent.
