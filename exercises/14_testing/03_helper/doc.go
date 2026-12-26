// I AM NOT DONE

// A test helper is a function your tests call to check something, so one
// assertion serves many cases. The testing package lets a helper say so,
// and failures are then reported at the line that called the helper, not
// at the line inside it.
//
// check_test.go reruns your tests against a broken ParseCelsius
// (temperature_mutant.go) and checks where the failures are reported.
//
// Run `go test -tags mutant ./exercises/14_testing/03_helper` and look at
// the line numbers in the failures.
//
// Ask yourself: Where should a failure be reported when the helper is called
// from ten places?
//
// Done when: With -tags mutant, every failure of TestParseCelsius in
// temperature_test.go is reported at the line that called assertTemp, not
// inside assertTemp, and ParseCelsius is still checked through assertTemp.
package temperature
