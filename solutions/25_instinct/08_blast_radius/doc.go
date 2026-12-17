// Before you change a package, know what the change reaches: every package
// that imports it, directly or through others, has to be rebuilt and
// retested, and so does any package whose tests import it. testdata/shop
// is a small module. A teammate wants to change package catalog and asks
// which packages CI must retest. Work it out from the import lines. go
// list prints them for you, run from inside the module. Imports lists only
// non-test imports; TestImports and XTestImports hold the ones in _test.go
// files, so print all three:
//
//	cd testdata/shop && go list -f '{{.ImportPath}} {{.Imports}} {{.TestImports}} {{.XTestImports}}' ./...
//
// TODO:
//  1. Write the answer in ANSWER: every package that must be retested
//     when catalog changes, catalog included, one full import path per
//     line, sorted. The test compares a SHA-256, so it can only say
//     right or wrong.
package blastradius
