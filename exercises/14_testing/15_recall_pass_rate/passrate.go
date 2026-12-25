// I AM NOT DONE

// A CI dashboard shows how healthy each build is as a percentage of tests
// passed. PassRate gives 0 for almost every build and 100 for a perfect
// one, and nothing in between, so a build with 3 of 4 tests passing looks
// the same as one with none. CI, continuous integration, means that a server
// builds the program and runs its tests after every change.
//
// Done when: PassRate(passed, total) returns the percentage of total that
// passed, as a float64 between 0 and 100 (PassRate(3, 4) is 75, and
// PassRate(1, 3) is 33.33 and a bit), and 0 when total is 0.
package passrate

// PassRate returns the percentage of tests that passed.
func PassRate(passed, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(passed / total * 100)
}
