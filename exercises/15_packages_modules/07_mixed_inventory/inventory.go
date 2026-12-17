// I AM NOT DONE

// Mixed: module paths, internal/, exported names, maps and sorting.
//
// testdata/inventory is a small command that a new hire started. It does
// not build, and the package that does the work is public by accident.
// Map iteration order is random, so a report that ranges over a map
// directly prints lines in a different order on every run. Sort the keys
// first with slices.Sorted and maps.Keys.
//
// Ask yourself: Which change alters what callers can import, and which
// alters the output?
//
// Done when: inside testdata/inventory, the module path is
// github.com/acme/inventory, the stock package can be imported only from
// inside the module, and go run ./cmd/inventory pear apple fig apple pear
// apple prints one "item count" line per item, sorted by item.
package inventory
