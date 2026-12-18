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
// wrong, and the comma-ok form never panics. The type asked for can be an
// interface too, which checks that the value has those methods.
//
// Done when: Describe returns the text in the test's table for each value
// (a string, int, bool, []string, nil, and "unsupported <type>" for anything
// else), and Flush flushes a writer that can flush and returns nil, without
// panicking, for one that cannot.
package describe

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Describe(v any) string {
	switch v := v.(type) {
	case string:
		return "string " + strconv.Quote(v)
	case int:
		return fmt.Sprintf("int %d", v)
	case bool:
		return fmt.Sprintf("bool %t", v)
	case []string:
		return "list " + strings.Join(v, ",")
	case nil:
		return "null"
	default:
		return fmt.Sprintf("unsupported %T", v)
	}
}

type flusher interface {
	Flush() error
}

// Flush flushes w if it buffers its output, and does nothing otherwise.
func Flush(w io.Writer) error {
	if f, ok := w.(flusher); ok {
		return f.Flush()
	}
	return nil
}
