07_maps/08_clone_overrides

A map variable is a kind of pointer, so a second variable gives a second name
and not a second map. With a package variable the effect lasts as long as the
program. The result then depends on which calls came before, so a test can
pass alone and fail together with others.
