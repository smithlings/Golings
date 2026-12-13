// Two ways to get the concrete value back out of an interface.
//
// A type switch picks a branch by dynamic type. Inside a case, v has that
// type:
//
//	switch v := value.(type) {
//	case int:
//		return v * 2
//	case nil:
//		return 0
//	default:
//		return -1
//	}
//
// A type assertion asks for one type. The one-value form panics if it is
// wrong, and the comma-ok form never panics:
//
//	c, ok := w.(io.Closer) // ok is false if w has no Close method
//
// That second form is how optional behaviour is checked: "if this writer
// can also flush, flush it".
//
// TODO:
//  1. Rewrite Describe as a type switch that handles every case in the test.
//  2. Fix Flush so it does not panic for writers without a Flush method.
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
