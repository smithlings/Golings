// I AM NOT DONE

// Measure before you optimise. A benchmark is a function named
// Benchmark<Name>(b *testing.B) in a _test.go file. Since Go 1.24 the loop
// is `for b.Loop()`. It runs the body as many times as the measurement
// needs, keeps setup before the loop out of the timing, and stops the
// compiler from optimising the call away.
//
//	func BenchmarkEncode(b *testing.B) {
//		order := sampleOrder() // setup, not timed
//		for b.Loop() {
//			Encode(order)
//		}
//	}
//
// Run benchmarks with -bench (plain `go test` skips them) and -benchmem
// for allocations:
//
//	go test -bench=. -benchmem ./exercises/14_testing/06_benchmark_loop
//
// TODO:
//  1. In render_test.go, write BenchmarkRender with b.Loop. Build the 1000
//     rows once, before the loop. Run it and note allocs/op.
//  2. Render builds its string with +=, which copies everything so far on
//     every row. Rewrite it with a strings.Builder and run the benchmark
//     again. check_test.go fails while Render allocates more than 20 times
//     per call.
//
// Ask yourself: What would the benchmark measure if the setup moved inside the
// loop?
package benchmarkloop

// Render formats the rows as a Markdown list: "- <row>\n" each.
func Render(rows []string) string {
	out := ""
	for _, row := range rows {
		out += "- " + row + "\n"
	}
	return out
}
