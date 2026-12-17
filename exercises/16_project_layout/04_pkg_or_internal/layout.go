// I AM NOT DONE

// golang-standards/project-layout popularised a pkg/ directory for "library
// code that is ok to use by external applications". It is a community
// repo, not an official standard, and pkg/ is its most argued-over part.
// Before you use it, decide whether other modules should import the code.
//
//   - An application (a service, a CLI) almost never wants that. Its
//     packages go under internal/, so you can refactor them without
//     breaking anyone.
//   - A library exports packages for others to use, and they usually sit
//     at the root (github.com/acme/money) instead of under pkg/.
//
// testdata/project is a billing service. Somebody put its packages under
// pkg/, and another team now imports pkg/invoices and breaks on every change.
//
// Ask yourself: Who breaks when this billing code moves under a different path?
//
// Done when: testdata/project has no pkg/, no other module can import its
// invoices package, go vet ./... is clean, and go run ./cmd/billing-api prints
// the same line as before.
package pkgorinternal
