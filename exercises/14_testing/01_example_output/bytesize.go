// I AM NOT DONE

// In this chapter the code is right and you write the tests. Edit the
// _test.go file each exercise names, then delete the marker here.
//
// An Example function is both a test and documentation. `go test` runs it
// and compares what it prints with the `// Output:` comment, and `go doc`
// and pkg.go.dev show it next to the function. Name it Example<Func>:
//
//	func ExampleTrim() {
//		fmt.Println(Trim("  hi  "))
//		// Output: hi
//	}
//
// For several lines, put each on its own comment line under `// Output:`.
//
// ExampleFormat in bytesize_test.go prints four lines but its Output block
// is empty, so it fails. Read Format below to see what it prints.
//
// Ask yourself: What does a passing Example show a reader that a plain test
// does not?
//
// Done when: ExampleFormat in bytesize_test.go passes, with an Output block
// that lists the four lines Format prints.
package bytesize

import "fmt"

// Format renders a byte count in binary units: 1536 is "1.5 KiB".
func Format(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for rest := n / unit; rest >= unit; rest /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
