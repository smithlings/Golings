// I AM NOT DONE

// Two ways to get the concrete value back out of an interface.
//
// A type switch picks a branch by dynamic type. Inside a case, v has that
// type:
//
//	switch v := value.(type) {
//	case time.Duration:
//		fmt.Println(v.Seconds()) // v is a time.Duration here
//	}
//
// A type assertion asks for one type. The one-value form panics if it is
// wrong, and the comma-ok form never panics.
//
// That second form is how optional behaviour is checked: "if this writer
// can also flush, flush it".
//
// Done when: Describe returns the text in the test's table for each value
// (a string, int, bool, []string, nil, and "unsupported <type>" for anything
// else), and Flush flushes a writer that can flush and returns nil, without
// panicking, for one that cannot.
package describe

import (
	"io"
	"strconv"
)

func Describe(v any) string {
	if s, ok := v.(string); ok {
		return "string " + strconv.Quote(s)
	}
	return "unknown"
}

type flusher interface {
	Flush() error
}

// Flush flushes w if it buffers its output, and does nothing otherwise.
func Flush(w io.Writer) error {
	return w.(flusher).Flush()
}
