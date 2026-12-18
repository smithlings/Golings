// Measure before you optimise. A benchmark is a function named
// Benchmark<Name>(b *testing.B) in a _test.go file. Since Go 1.24 the loop
// is `for b.Loop()`. It runs the body as many times as the measurement
// needs, keeps setup before the loop out of the timing, and stops the
// compiler from optimising the call away.
//
//	func BenchmarkSort(b *testing.B) {
//		for _, size := range []int{10, 10000} {
//			b.Run(fmt.Sprint(size), func(b *testing.B) {
//				data := randomInts(size) // setup, not timed
//				for b.Loop() {
//					Sort(slices.Clone(data))
//				}
//			})
//		}
//	}
//
// Run benchmarks with -bench (plain `go test` skips them) and -benchmem
// for allocations:
//
//	go test -bench=. -benchmem ./exercises/14_testing/06_benchmark_loop
//
// Render builds its string with +=, which copies everything so far on
// every row. check_test.go fails while Render allocates more than 20 times
// per call. Run the benchmark before and after you change Render.
//
// Ask yourself: What would the benchmark measure if the setup moved inside the
// loop?
//
// Done when: render_test.go has a BenchmarkRender that calls Render in a for
// b.Loop() loop on 1000 rows built before the loop, and Render, with the same
// output, allocates at most 20 times per call.
package benchmarkloop

import "strings"

// Render formats the rows as a Markdown list: "- <row>\n" each.
func Render(rows []string) string {
	var out strings.Builder
	for _, row := range rows {
		out.WriteString("- ")
		out.WriteString(row)
		out.WriteByte('\n')
	}
	return out.String()
}
