// I AM NOT DONE

// Mixed: module paths, internal/, exported names, maps and sorting.
//
// testdata/inventory is a small command that a new hire started. It does
// not build, and the package that does the work is public by accident.
// Map iteration order is random, so a report that ranges over a map
// directly prints lines in a different order on every run. Sort the keys
// first with slices.Sorted and maps.Keys.
//
// TODO, all inside testdata/inventory:
//  1. The module is published at github.com/acme/inventory: fix go.mod.
//  2. Move stock/ to internal/stock/ and fix the import in cmd/inventory.
//  3. Export what main needs from the stock package.
//  4. Implement Report: one "item count" line per item, sorted by item.
//
// Ask yourself: Which TODO changes what callers can import, and which changes
// the output?
package inventory
