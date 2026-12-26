// Wrong: stops the panic and starts another one with its text, so the caller loses the error in it.

package photolog

import (
	"fmt"
	"time"
)

func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) (err error) {
	start, copied := clock(), 0
	defer func() {
		r := recover()
		writeLine(fmt.Sprintf("%d photos in %v", copied, clock().Sub(start)))
		if r != nil {
			panic(fmt.Sprint(r))
		}
	}()
	for _, p := range photos {
		if err := copyOne(p); err != nil {
			return fmt.Errorf("copy %s: %w", p, err)
		}
		copied++
	}
	return nil
}
