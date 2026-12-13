// I AM NOT DONE

// A test helper is a function your tests call to check something. When it
// fails, t.Errorf reports the file and line of the t.Errorf call. That
// line is inside the helper and the same for every case, so it does not
// tell you which call failed.
//
// t.Helper() marks a function as a helper, so failures inside it are
// reported at the line that called it instead:
//
//	func assertStatus(t *testing.T, resp *http.Response, want int) {
//		t.Helper()
//		if resp.StatusCode != want {
//			t.Errorf("status = %d, want %d", resp.StatusCode, want)
//		}
//	}
//
// check_test.go runs your tests against a broken ParseCelsius
// (temperature_mutant.go) and looks at where the failures are reported.
//
// TODO (edit temperature_test.go):
//  1. Run `go test -tags mutant ./exercises/14_testing/03_helper` and look
//     at the line numbers in the failures.
//  2. Make assertTemp a proper helper so they point at each call instead.
package temperature
