// I AM NOT DONE

// A table-driven test lists cases as data and loops over them. t.Run gives
// each case its own named subtest, so a failure says which case broke and
// `go test -run 'TestClamp/above'` reruns only that one:
//
//	tests := []struct {
//		name           string
//		n, lo, hi, want int
//	}{
//		{"inside", 5, 0, 10, 5},
//		{"above", 15, 0, 10, 10},
//	}
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//			if got := Clamp(tc.n, tc.lo, tc.hi); got != tc.want {
//				t.Errorf("Clamp(%d, %d, %d) = %d, want %d",
//					tc.n, tc.lo, tc.hi, got, tc.want)
//			}
//		})
//	}
//
// check_test.go grades this exercise. It builds three broken copies of
// Slugify (the slug_mutant*.go files) and runs your TestSlugify against
// each. A good test fails on every broken copy and passes on the real one.
//
// Slugify promises lowercase output, one dash between words however much
// punctuation or space separates them, and no dash at either end.
//
// Ask yourself: Without t.Run, which case does a failure name, and what do you
// lose when rerunning one?
//
// Done when: TestSlugify in slug_test.go runs each case as a t.Run subtest,
// passes on the real Slugify, and fails on every mutant.
package slug
