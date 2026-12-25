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
// testdata/project is a billing service. Somebody put all its packages under
// pkg/, and now other teams use them:
//
//   - The accounting team has a program in testdata/accounting. It reads the
//     messages that billing sends, and takes their type from billing. When the
//     type changes, accounting wants to see it in its build.
//   - The web shop imports pkg/invoices for the 30 days, and breaks on every
//     change. The date is in each message, so the shop is going to use that.
//
// Ask yourself: Which of these packages is a promise to somebody else?
//
// Done when:
//
//   - testdata/project has no pkg/, go vet ./... is clean, and go run
//     ./cmd/billing-api prints the same two lines as before.
//   - go run . in testdata/accounting prints the same line as before, with the
//     type from billing. You may change that program too.
//   - Other modules can import what accounting needs, and nothing else.
package pkgorinternal
