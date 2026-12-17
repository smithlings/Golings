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
// TODO, inside testdata/project:
//  1. Move pkg/config and pkg/invoices under internal/.
//  2. Fix the imports in cmd/billing-api/main.go and delete pkg/.
//
// Ask yourself: Who breaks when this billing code moves under a different path?
package pkgorinternal
