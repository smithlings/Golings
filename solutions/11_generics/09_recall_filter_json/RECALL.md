05_slices/08_nil_vs_empty

Filter declares its result with var out []T, so when nothing matches it
returns a nil slice, which encoding/json writes as null. The generic type
parameter changes nothing about that. Starting from an empty non-nil slice
makes the result encode as [].
