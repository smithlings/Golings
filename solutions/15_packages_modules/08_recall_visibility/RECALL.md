01_basics/03_constants_iota

The visibility constants started at iota, so the first one, Public, was 0.
That is also the value of a Package nobody filled in and of anything Parse
did not recognise, so a typo in a manifest opened the package to everyone.
Skipping 0 in the block makes the unset value mean "no visibility", which
no one may import.
