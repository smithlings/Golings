// I AM NOT DONE

// A table-driven test lists cases as data and loops over them. t.Run gives
// each case its own named subtest, so a failure says which case broke and
// `go test -run 'TestParse/negative'` reruns only that one:
//
//	tests := []struct {
//		name string
//		in   string
//		want int
//	}{
//		{"plain", "42", 42},
//		{"negative", "-7", -7},
//	}
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//			if got := Parse(tc.in); got != tc.want {
//				t.Errorf("Parse(%q) = %d, want %d", tc.in, got, tc.want)
//			}
//		})
//	}
//
// check_test.go grades this exercise. It builds three broken copies of
// Slugify (the slug_mutant*.go files) and runs your TestSlugify against
// each. A good test fails on every broken copy and passes on the real one.
//
// TODO (edit slug_test.go):
//  1. Turn TestSlugify into a table run with t.Run subtests.
//  2. Add cases until every mutant is caught. Think about what Slugify
//     promises: lowercase output, one dash between words however much
//     punctuation or space separates them, no dash at either end.
//
// Ask yourself: Without t.Run, which case does a failure name, and what do you
// lose when rerunning one?
package slug
