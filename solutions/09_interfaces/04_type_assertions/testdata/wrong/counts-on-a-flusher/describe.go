// Wrong: a buffer cannot flush, and the assertion panics.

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
	case int, int64:
		return fmt.Sprintf("int %d", v) // v is still an any here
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
	return w.(flusher).Flush()
}
