// I AM NOT DONE

// A test helper is a function your tests call to check something, so one
// assertion serves many cases. Calling t.Helper() first marks it as a
// helper, and its failures are then reported at the line that called it:
//
//	func assertStatus(t *testing.T, got, want int) {
//		t.Helper() // then compare and call t.Errorf as usual
//	}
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
